package admiral

import (
	"context"
	"testing"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sruntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/cache"
)

// Workers block in queue.Get(), so closing stopCh has to shut the queue down
// or the worker goroutines stay parked after a cluster refresh (issue #122).
func TestControllerStopShutsDownQueue(t *testing.T) {
	cs := fake.NewSimpleClientset()
	inf := cache.NewSharedIndexInformer(&cache.ListWatch{
		ListFunc: func(o metav1.ListOptions) (k8sruntime.Object, error) {
			return cs.CoreV1().Pods("").List(context.TODO(), o)
		},
		WatchFunc: func(o metav1.ListOptions) (watch.Interface, error) {
			return cs.CoreV1().Pods("").Watch(context.TODO(), o)
		},
	}, &v1.Pod{}, 0, cache.Indexers{})
	stop := make(chan struct{})
	c := NewController("stop-test", "c", stop, nil, inf)
	time.Sleep(300 * time.Millisecond)
	if c.queue.ShuttingDown() {
		t.Fatal("queue shut down before stop")
	}
	close(stop)
	deadline := time.Now().Add(3 * time.Second)
	for !c.queue.ShuttingDown() {
		if time.Now().After(deadline) {
			t.Fatal("queue still running after stopCh closed, workers stay parked")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
