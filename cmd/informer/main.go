package main

import (
	// "context"
	"flag"
	"fmt"
	"time"

	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	labels "k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	startTime := time.Now()
	fmt.Println("Script started")
	kubeconfig := flag.String("kubeconfig", "/home/daniel/.kube/config", "Kube config path")
	//	namespace := flag.String("namespace", "default", "Namespace name")
	flag.Parse()

	myConfig, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		panic(err)
	}
	myClient, err := kubernetes.NewForConfig(myConfig)

	//	pods, err := myClient.CoreV1().Pods(*namespace).List(context.TODO(), metav1.ListOptions{})
	//	if err != nil {
	//		panic(err)
	//	}
	//	for _, pod := range pods.Items {
	//		fmt.Printf("Pod: %v\n", pod.Name)
	//	}

	informerFactory := informers.NewSharedInformerFactory(myClient, 10*time.Second)

	// podInformer := informerFactory.Core().V1().Pods()
	podInformer := informerFactory.Core().V1().Pods()
	podInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(new interface{}) {
			fmt.Println("Add was called")
		},
		UpdateFunc: func(old, new interface{}) {
			fmt.Println("update was called")
		},
		DeleteFunc: func(obj interface{}) {
			fmt.Println("delete was called")
		},
	})

	informerFactory.Start(wait.NeverStop)
	informerFactory.WaitForCacheSync(wait.NeverStop)
	// pod, err := podInformer.Lister().Pods("default").Get("default")
	// fmt.Println(pod)
	pods, err := podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = podInformer.Lister().Pods("").List(labels.Everything())
	for _, pod := range pods {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	duration := time.Since(startTime)
	fmt.Printf("time spent: %v\n", duration)
}
