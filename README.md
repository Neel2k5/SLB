# **SLB — Simple Load Balancer**

SLB (Simple Load Balancer) is a lightweight load balancer written in Go.  
It uses a **weighted round-robin algorithm** to distribute incoming HTTP requests across backend servers.  
The focus of the project is simplicity, modularity, and extensibility.

---

## **📦 ADTs**

1. [HostListNode](docs/HostListNode.md)  
2. [HostList](docs/HostList.md)  
3. [SLB](docs/SLB.md)  

---

## **⚙️ Features**
- Weighted round-robin scheduling  
- Modular design with clean data structures  
- Circular linked list implementation for host traversal  
- Easy to extend with:
  - Health checks  
  - Reverse proxy support  
  - Dynamic configuration  
  - Logging and monitoring  

---

## **🛠 Project Status**
SLB is under active development.  
Core list structures are implemented, and the HTTP server integration is in progress.  
Admin IP check, dynamic host add/remove, and scaling are **under development**.

---

## **📋 Basic Usage**

To use SLB, you need:

1. **Backend servers running** on different IPs or ports.
   - Example: small HTTP servers that respond with their identifier.
   - They can be simple Go servers or Docker containers.

2. **Initialize the SLB instance** and provide the backend hosts:

```go
package main

import (
	"log"

	hostlist "github.com/Neel2k5/SimpleLoadBalancer/ADTs/HostList"
	lb "github.com/Neel2k5/SimpleLoadBalancer/ADTs/LB"
)

func main() {
	// Admin list (optional)
	admins := []string{"127.0.0.1"}

	// Initialize SLB
	slb := lb.InitSLB(admins)

	// Initialize backend host list
	hosts := []hostlist.HostData{
		{Host: "localhost:8081", HostCapacity: 5, HostState: true},
		{Host: "localhost:8082", HostCapacity: 5, HostState: true},
		{Host: "localhost:8083", HostCapacity: 5, HostState: true},
	}

	slb.InitHostList(hosts)

	// Start SLB on default port 8080
	log.Println("Starting SLB on port 8080...")
	slb.Start("8080")
}
```

3. **Start backend servers** on the ports/IPs you specify in the `HostData` list.  
4. **Start SLB**, and it will proxy incoming HTTP requests to the next available backend server.  

> ⚠️ Admin management and dynamic host updates are **under development**.

---

## **📜 License**
[Apache 2.0](LICENSE)
