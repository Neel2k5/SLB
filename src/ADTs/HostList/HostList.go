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

import (
	"errors"
	"sync"
)

// HostList represents a *thread-safe*, circular singly-linked list of hosts.
// It is used as the core data structure for round-robin load balancing.
//
// Concurrency:
//   - All modifications to the list structure (Insert, DeleteNext, Next)
//     are protected by `Mu`.
//   - HostData itself may have its own internal mutex depending on use.
//
// Behavior:
//   - `Current` points to the active node in the circular rotation.
//   - Calling `Next()` moves the pointer forward.
//   - Insertions always occur *after* the current node.
//   - If the list is empty, inserting the first node makes it point to itself.
type HostList struct {
	Current   *HostListNode // Current position in the round-robin cycle
	HostCount int           // Number of nodes currently in the list
	Mu        sync.Mutex    // Protects the list structure
}

// Insert adds a new host node *after the current node*.
//
// Behavior:
//   - If the list is empty, the new node becomes the only node and points to itself.
//   - If not empty, the new node is placed directly after `Current`
//     while preserving circularity.
//
// Thread-safe.
func (hl *HostList) Insert(dt *HostData) {
	newNode := &HostListNode{Data: dt}

	hl.Mu.Lock()
	defer hl.Mu.Unlock()

	// Empty list → new circular list
	if hl.Current == nil {
		newNode.NextHost = newNode
		hl.Current = newNode
		hl.HostCount = 1
		return
	}

	// Insert new node after current
	newNode.NextHost = hl.Current.NextHost
	hl.Current.NextHost = newNode
	hl.HostCount++
}

// DeleteNext removes the node *immediately after* the current node.
//
// Behavior:
//   - If the list is empty: no-op.
//   - If there is only one node, deleting the next node empties the list.
//   - Otherwise, skips over the target node and re-links the list.
//
// Thread-safe.
func (hl *HostList) DeleteNext() {
	if hl.Current == nil {
		return
	}

	hl.Mu.Lock()
	defer hl.Mu.Unlock()

	next := hl.Current.NextHost

	// Only one node in the list
	if next == hl.Current {
		hl.Current = nil
		hl.HostCount = 0
		return
	}

	// Skip the next node
	hl.Current.NextHost = next.NextHost
	hl.HostCount--
}

// Next moves the round-robin pointer forward by one
// and returns the HostData of the next host.
//
// Behavior:
//   - If the list is empty, returns nil.
//   - Advances the `Current` pointer to the next node.
//
// Thread-safe.
func (hl *HostList) Next() *HostData {
	if hl.Current == nil {
		return nil
	}

	hl.Mu.Lock()
	defer hl.Mu.Unlock()

	hl.Current = hl.Current.NextHost
	return hl.Current.Data
}

// NextUsable advances the round-robin pointer to the next *usable* host
// and returns its HostData.
//
// Behavior:
//   - A "usable" host is one whose `HostState` is true and whose
//     `HostLoad` is less than `HostCapacity`.
//   - If the list is empty, returns `nil` and an error "empty list".
//   - If no usable host is found after a full cycle, returns `nil`
//     and an error "no usable hosts".
//   - The method traverses the list starting from the current node,
//     moving forward in a circular fashion until a usable host is found
//     or a full cycle is completed.
//
// Concurrency:
//   - Thread-safe: locks the HostList while traversing to prevent
//     concurrent modifications.
//   - Each HostData's internal mutex is used while reading/modifying
//     `HostLoad` and `HostState` to ensure safe concurrent access.
func (hl *HostList) NextUsable() (*HostData, error) {
	hl.Mu.Lock()
	defer hl.Mu.Unlock()
	if hl.HostCount == 0 {
		return nil, errors.New("empty list")
	}
	start := hl.Current
	for {
		hl.Current = hl.Current.NextHost
		host := hl.Current.Data
		host.Mu.Lock()
		usable := host.HostState && host.HostLoad < host.HostCapacity
		host.Mu.Unlock()

		if usable {
			return host, nil
		}

		if hl.Current == start {
			return nil, errors.New("no usable hosts")
		}

	}
}

// CurrentHost returns the HostData stored in the current node.
//
// Behavior:
//   - If list is empty, returns nil.
//   - Does NOT advance the round-robin pointer.
//
// Thread-safe.
func (hl *HostList) CurrentHost() *HostData {
	hl.Mu.Lock()
	defer hl.Mu.Unlock()

	if hl.Current == nil {
		return nil
	}
	return hl.Current.Data
}
