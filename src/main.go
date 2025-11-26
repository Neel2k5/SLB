package main

// Simulating basic usage
import (
	"log"

	hostlist "github.com/Neel2k5/SimpleLoadBalancer/ADTs/HostList"
	lb "github.com/Neel2k5/SimpleLoadBalancer/ADTs/LB"
)

func main() {

	admins := []string{"127.0.0.1"}
	slb := lb.InitSLB(admins)
	hosts := []hostlist.HostData{
		{Host: "localhost:8083", HostCapacity: 5, HostState: true},
		{Host: "localhost:8082", HostCapacity: 5, HostState: true},
		{Host: "localhost:8081", HostCapacity: 5, HostState: true},
	}

	slb.InitHostList(hosts)
	log.Println("Starting SLB on port 8080...")
	slb.Start("8080")
}
