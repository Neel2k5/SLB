//  Copyright 2025 Swapnaneel Dutta

//    Licensed under the Apache License, Version 2.0 (the "License");
//    you may not use this file except in compliance with the License.
//    You may obtain a copy of the License at

//        http://www.apache.org/licenses/LICENSE-2.0

//    Unless required by applicable law or agreed to in writing, software
//    distributed under the License is distributed on an "AS IS" BASIS,
//    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//    See the License for the specific language governing permissions and
//    limitations under the License.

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

// InitSLB initializes a new SLB instance with the given admin IPs.
func InitSLB(adminList []string) *SLB {
	slb := &SLB{
		HostListCycle: hostlist.HostList{},
		AdminList:     adminList,
		SLBPort:       "8080", // default port
	}
	return slb
}

// InitHostList inserts all given HostData entries into the circular HostList.
func (slb *SLB) InitHostList(hostList []hostlist.HostData) {
	for i := range hostList {
		slb.HostListCycle.Insert(&hostList[i])
	}
}

// ServeHTTP handles incoming HTTP requests and proxies them to the next usable backend host.
func (slb *SLB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	startTime := time.Now()

	// Admin check
	// clientIP := r.RemoteAddr
	// isAdmin := false
	// for _, ip := range slb.AdminList {
	// 	if ip == clientIP {
	// 		isAdmin = true
	// 		break
	// 	}
	// }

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

	// Log the routing
	log.Printf("[INFO] Routing request %s %s -> %s", r.Method, r.URL.Path, host.Host)

	// Reverse proxy the request to the backend
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ServeHTTP(w, r)
}

// Start launches the SLB HTTP server on the specified port.
func (slb *SLB) Start(port string) {
	if port == "" {
		port = slb.SLBPort
	}
	log.Printf("[INFO] SLB starting on port %s...", port)
	if err := http.ListenAndServe(":"+port, slb); err != nil {
		log.Fatalf("[FATAL] Failed to start SLB: %v", err)
	}
}
