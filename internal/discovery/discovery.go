// Package discovery resolves a kubectl-style target (svc/foo, deploy/bar, or a
// label selector) into a live set of ready pod endpoints.
package discovery

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

// Endpoint is one ready pod. Ports[i] is the container port for the i-th
// requested remote port.
type Endpoint struct {
	Pod   string
	IP    string
	Ports []int32
}

// portRef is a remote port that may need per-pod resolution.
type portRef struct {
	num  int32  // fixed container port, if non-zero
	name string // named container port, resolved per pod
}

// Target is a resolved set of pods plus how to map requested ports onto them.
type Target struct {
	Namespace   string
	Selector    labels.Selector
	Description string
	ports       []portRef
}

// Resolve turns a target ("svc/name", "deploy/name", ..., or "" with a label
// selector) and remote port specs into a Target.
func Resolve(ctx context.Context, cs kubernetes.Interface, ns, target, selector string, remotes []string) (*Target, error) {
	t := &Target{Namespace: ns}

	if target == "" {
		if selector == "" {
			return nil, fmt.Errorf("either TYPE/NAME or --selector is required")
		}
		sel, err := labels.Parse(selector)
		if err != nil {
			return nil, fmt.Errorf("invalid selector: %w", err)
		}
		t.Selector, t.Description = sel, "pods{"+selector+"}"
		return t, t.containerPorts(remotes)
	}

	kind, name, ok := strings.Cut(target, "/")
	if !ok || name == "" {
		return nil, fmt.Errorf("target must be TYPE/NAME, got %q", target)
	}
	t.Description = target

	var podSel *metav1.LabelSelector
	switch strings.ToLower(kind) {
	case "svc", "service", "services":
		svc, err := cs.CoreV1().Services(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if len(svc.Spec.Selector) == 0 {
			return nil, fmt.Errorf("service %s/%s has no selector", ns, name)
		}
		t.Selector = labels.SelectorFromSet(svc.Spec.Selector)
		return t, t.servicePorts(svc, remotes)
	case "deploy", "deployment", "deployments":
		d, err := cs.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		podSel = d.Spec.Selector
	case "sts", "statefulset", "statefulsets":
		s, err := cs.AppsV1().StatefulSets(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		podSel = s.Spec.Selector
	case "rs", "replicaset", "replicasets":
		r, err := cs.AppsV1().ReplicaSets(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		podSel = r.Spec.Selector
	case "ds", "daemonset", "daemonsets":
		d, err := cs.AppsV1().DaemonSets(ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		podSel = d.Spec.Selector
	default:
		return nil, fmt.Errorf("unsupported target type %q (use svc, deploy, sts, rs, ds)", kind)
	}

	sel, err := metav1.LabelSelectorAsSelector(podSel)
	if err != nil {
		return nil, err
	}
	t.Selector = sel
	return t, t.containerPorts(remotes)
}

// servicePorts maps service ports to their targetPorts.
func (t *Target) servicePorts(svc *corev1.Service, remotes []string) error {
	for _, r := range remotes {
		var sp *corev1.ServicePort
		for i := range svc.Spec.Ports {
			p := &svc.Spec.Ports[i]
			if p.Name == r || strconv.Itoa(int(p.Port)) == r {
				sp = p
				break
			}
		}
		if sp == nil {
			return fmt.Errorf("service %s has no port %q", svc.Name, r)
		}
		switch {
		case sp.TargetPort.Type == intstr.String:
			t.ports = append(t.ports, portRef{name: sp.TargetPort.StrVal})
		case sp.TargetPort.IntVal != 0:
			t.ports = append(t.ports, portRef{num: sp.TargetPort.IntVal})
		default:
			t.ports = append(t.ports, portRef{num: sp.Port})
		}
	}
	return nil
}

// containerPorts treats remotes as container port numbers or names.
func (t *Target) containerPorts(remotes []string) error {
	for _, r := range remotes {
		if n, err := strconv.Atoi(r); err == nil {
			if n <= 0 || n > 65535 {
				return fmt.Errorf("invalid port %d", n)
			}
			t.ports = append(t.ports, portRef{num: int32(n)})
		} else {
			t.ports = append(t.ports, portRef{name: r})
		}
	}
	return nil
}

func (t *Target) resolvePorts(pod *corev1.Pod) ([]int32, error) {
	out := make([]int32, len(t.ports))
	for i, ref := range t.ports {
		if ref.num != 0 {
			out[i] = ref.num
			continue
		}
		found := false
	search:
		for _, c := range pod.Spec.Containers {
			for _, cp := range c.Ports {
				if cp.Name == ref.name {
					out[i], found = cp.ContainerPort, true
					break search
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("pod %s has no container port named %q", pod.Name, ref.name)
		}
	}
	return out, nil
}

func isReady(p *corev1.Pod) bool {
	if p.DeletionTimestamp != nil || p.Status.Phase != corev1.PodRunning || p.Status.PodIP == "" {
		return false
	}
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

// Watch streams the ready endpoint set to onChange until ctx is cancelled.
// onChange is called once after the initial sync and then on every change.
func (t *Target) Watch(ctx context.Context, cs kubernetes.Interface, log *slog.Logger, onChange func([]Endpoint)) error {
	factory := informers.NewSharedInformerFactoryWithOptions(cs, 0,
		informers.WithNamespace(t.Namespace),
		informers.WithTweakListOptions(func(o *metav1.ListOptions) { o.LabelSelector = t.Selector.String() }),
	)
	pods := factory.Core().V1().Pods()

	trigger := make(chan struct{}, 1)
	notify := func(any) {
		select {
		case trigger <- struct{}{}:
		default:
		}
	}
	if _, err := pods.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    notify,
		UpdateFunc: func(_, n any) { notify(n) },
		DeleteFunc: notify,
	}); err != nil {
		return err
	}

	factory.Start(ctx.Done())
	defer factory.Shutdown()
	if !cache.WaitForCacheSync(ctx.Done(), pods.Informer().HasSynced) {
		return fmt.Errorf("pod cache did not sync: %w", ctx.Err())
	}
	notify(nil)

	var last []Endpoint
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-trigger:
		}
		list, err := pods.Lister().List(labels.Everything())
		if err != nil {
			return err
		}
		eps := make([]Endpoint, 0, len(list))
		for _, p := range list {
			if !isReady(p) {
				continue
			}
			ports, err := t.resolvePorts(p)
			if err != nil {
				log.Warn("skipping pod", "pod", p.Name, "err", err)
				continue
			}
			eps = append(eps, Endpoint{Pod: p.Name, IP: p.Status.PodIP, Ports: ports})
		}
		slices.SortFunc(eps, func(a, b Endpoint) int { return strings.Compare(a.Pod, b.Pod) })
		if !slices.EqualFunc(last, eps, endpointEqual) || last == nil {
			last = eps
			onChange(eps)
		}
	}
}

func endpointEqual(a, b Endpoint) bool {
	return a.Pod == b.Pod && a.IP == b.IP && slices.Equal(a.Ports, b.Ports)
}
