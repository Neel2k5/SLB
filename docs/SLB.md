
# **SLB (Simple Load Balancer)**

The `lb` package implements a simple **HTTP load balancer** using **round-robin scheduling** and weighted host selection. It uses `HostList` as the underlying ADT to manage backend hosts and handles proxying requests to available hosts.

---

## **SLB Struct**

`SLB` represents the load balancer instance.

### **Fields**
| Field          | Type                     | Description |
|----------------|-------------------------|-------------|
| `HostListCycle`| hostlist.HostList       | Circular linked list managing backend hosts for round-robin traversal |
| `AdminList`    | []string                | List of admin IPs allowed to modify backend hosts dynamically (currently under development) |
| `SLBPort`      | string                  | Port on which the SLB listens (default: "8080") |

---

## **Functions**

### `InitSLB(adminList []string) *SLB`

Initializes a new SLB instance with a list of admin IPs.

**Parameters**
| Parameter   | Type      | Description |
|------------|-----------|-------------|
| `adminList`| []string  | IP addresses of administrators who can manage hosts |

**Returns**
| Return Type | Description |
|------------|-------------|
| `*SLB`     | Pointer to the initialized SLB instance |

---

### `InitHostList(hostList []hostlist.HostData)`

Populates the SLB with backend hosts by inserting each `HostData` into the circular `HostList`.

**Parameters**
| Parameter   | Type                | Description |
|------------|-------------------|-------------|
| `hostList` | []hostlist.HostData | List of backend hosts to manage |

---

### `ServeHTTP(w http.ResponseWriter, r *http.Request)`

Handles incoming HTTP requests and proxies them to the next usable backend host using **round-robin scheduling**. 

**Behavior**
- Picks the next usable backend host from `HostListCycle`.
- Increments `HostLoad` before proxying.
- Decrements `HostLoad` when request completes using `defer`.
- Uses `httputil.NewSingleHostReverseProxy` to proxy the request.
- Logs request routing, backend host, duration, and load.

> ⚠️ Admin check and dynamic host management are **still under development**.

**Parameters**
| Parameter | Type                      | Description |
|-----------|---------------------------|-------------|
| `w`       | http.ResponseWriter       | Writer to send HTTP response |
| `r`       | *http.Request            | Incoming HTTP request |

---

### `Start(port string)`

Starts the SLB HTTP server on the specified port.

**Behavior**
- If `port` is empty, uses `SLBPort` field.
- Begins listening for incoming HTTP requests.
- Logs startup and fatal errors.

**Parameters**
| Parameter | Type     | Description |
|-----------|---------|-------------|
| `port`    | string  | Port to start the SLB server on (optional) |

---

## **Source**

```go
package lb

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	hostlist "github.com/Neel2k5/SimpleLoadBalancer/ADTs/HostList"
)

// SLB represents the Simple Load Balancer.
type SLB struct {
	HostListCycle hostlist.HostList
	AdminList     []string
	SLBPort       string
}

func InitSLB(adminList []string) *SLB {
	slb := &SLB{
		HostListCycle: hostlist.HostList{},
		AdminList:     adminList,
		SLBPort:       "8080",
	}
	return slb
}

func (slb *SLB) InitHostList(hostList []hostlist.HostData) {
	for i := range hostList {
		slb.HostListCycle.Insert(&hostList[i])
	}
}

func (slb *SLB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Pick the next usable host
	host, err := slb.HostListCycle.NextUsable()
	if err != nil {
		log.Printf("[ERROR] No available backend hosts for request %s %s", r.Method, r.URL.Path)
		http.Error(w, "No available backend hosts", http.StatusServiceUnavailable)
		return
	}

	// Increment host load
	host.Mu.Lock()
	host.HostLoad++
	host.Mu.Unlock()

	// Decrement host load when done
	defer func() {
		host.Mu.Lock()
		host.HostLoad--
		host.Mu.Unlock()
		duration := time.Since(startTime)
		log.Printf("[INFO] Request %s %s -> %s handled in %v | Load: %d/%d",
			r.Method, r.URL.Path, host.Host, duration, host.HostLoad, host.HostCapacity)
	}()

	// Parse backend host URL
	targetURL, err := url.Parse("http://" + host.Host)
	if err != nil {
		log.Printf("[ERROR] Invalid backend host %s: %v", host.Host, err)
		http.Error(w, "Invalid backend host", http.StatusInternalServerError)
		return
	}

	log.Printf("[INFO] Routing request %s %s -> %s", r.Method, r.URL.Path, host.Host)

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ServeHTTP(w, r)
}

func (slb *SLB) Start(port string) {
	if port == "" {
		port = slb.SLBPort
	}
	log.Printf("[INFO] SLB starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, slb); err != nil {
		log.Fatalf("[FATAL] Failed to start SLB: %v", err)
	}
}
```

---

> ⚠️ **Note:** Admin IP check, dynamic host add/remove, and scaling functionality are **under development** and not implemented in this version.

[Back](../README)
[Previous](./HostList.md)
