package main

import (
	// "context"
	"context"
	"flag"
	"fmt"
	"time"

	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	//labels "k8s.io/apimachinery/pkg/labels"
	//"k8s.io/apimachinery/pkg/util/wait"
	//"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	//"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	fmt.Println("Script started")
	startTime := time.Now()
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


	pods, err := myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		fmt.Printf("Pod: %#v\n", pod.Name)
	}


	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}
	pods, err = myClient.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		panic(err)
	}
	for _, pod := range pods.Items {
		// fmt.Printf("Pod: %#v\n", pod)
		fmt.Printf("Pod: %#v\n", pod.Name)
	}

	duration := time.Since(startTime)
	fmt.Printf("Execution time: %v\n", duration)


}
