package plugin

import (
	"context"
	"os/exec"
	"strings"
	"strconv"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	fwk "k8s.io/kube-scheduler/framework"
	"k8s.io/kubernetes/pkg/scheduler/framework"
)

type NetworkScheduler struct {
	handle framework.Handle
}

func (ps *NetworkScheduler) Filter(_ context.Context, _ fwk.CycleState, _ *v1.Pod, nodeInfo fwk.NodeInfo) *fwk.Status {
	node := nodeInfo.Node()
	if node == nil {
		return fwk.NewStatus(fwk.Error, "node is nil")
	}

	for _, addr := range node.Status.Addresses {
		ip := addr.Address
		out, err := exec.Command("ping", "-c", "1", ip).Output()
		if err != nil {
			return fwk.NewStatus(fwk.Error, err.Error())
		}
		timeindex := strings.Index(string(out), "time") + 5
		delaytime, err := strconv.ParseFloat(string(out[timeindex:(timeindex+6)]), 32)
		if err != nil {
			return fwk.NewStatus(fwk.Error, err.Error())
		}
		if delaytime > 200.0 {
			return fwk.NewStatus(fwk.Error, "node network delay too high")
		}
	}
	return fwk.NewStatus(fwk.Success)
}

const Name = "NetworkScheduler"

func (ps *NetworkScheduler) Name() string{
	return Name
}

func New(_ context.Context, _ runtime.Object, h framework.Handle) (framework.Plugin, error) {
	return &NetworkScheduler{handle: h}, nil
}
