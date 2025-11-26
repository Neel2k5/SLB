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

package hostlist

import "sync"

// HostData stores all metadata associated with a backend host in the
// load-balancing system. Each host tracks its capacity, current load, and
// whether it is active (healthy) and eligible to receive traffic.
//
// Concurrency:
//   - HostLoad and HostState may be modified by multiple goroutines handling
//     incoming requests. The embedded mutex `Mu` protects updates to these
//     fields on a per-host basis.
//
// Fields:
//   - Host:         Hostname or IP address of the backend server.
//   - HostCapacity: Maximum load or weight assigned to this host.
//   - HostLoad:     Current active load (typically incremented/decremented
//                   on request start/end).
//   - HostState:    Indicates whether the host is healthy/active.
//   - Mu:           Mutex ensuring thread-safe updates to this host's state.
type HostData struct {
	Host         string `json:"Host"`
	HostCapacity int    `json:"HostCapacity"`
	HostLoad     int    `json:"HostLoad"`
	HostState    bool   `json:"HostState"`
	Mu           sync.Mutex
}

// HostListNode represents one node within the circular singly-linked list used
// for round-robin load balancing. Each node wraps a pointer to HostData and
// a pointer to the next node in the cycle.
//
// Behavior:
//   - When part of a HostList, NextHost always points to another HostListNode,
//     forming a circular structure.
//   - The HostList does *not* copy HostData. It stores pointers so updates to
//     host state are shared across all components using the list.
type HostListNode struct {
	Data     *HostData     `json:"Data"`     // Metadata for this host
	NextHost *HostListNode `json:"NextHost"` // Next node in the circular list
}
