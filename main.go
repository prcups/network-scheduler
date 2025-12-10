package main

import (
	"os"
	"networkscheduler/plugin"
	"k8s.io/kubernetes/cmd/kube-scheduler/app"
	"k8s.io/component-base/cli"
	"k8s.io/klog/v2"
)

func main() {
	klog.InitFlags(nil)
	defer klog.Flush()

	// 创建新的调度器对象
	command := app.NewSchedulerCommand(
		// 告诉调度器要加载一个额外的调度插件
		app.WithPlugin(plugin.Name, plugin.New),
	)

	code := cli.Run(command)
	os.Exit(code)
}
