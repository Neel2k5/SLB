# **HostList**

`HostList` is a **thread-safe circular singly linked list** designed for **round-robin and weighted round-robin load balancing**.  
It maintains an internal pointer (`Current`) that moves in a circular manner across backend hosts, supporting safe concurrent access.

This data structure powers the core scheduling behavior of **SLB**.

---

## **📘 Purpose**

`HostList` enables:

- Efficient O(1) insertion  
- O(1) deletion (removing the next node)  
- Constant-time circular iteration  
- Safe concurrent access through a mutex  
- Selection of the next usable host based on load and state

It is the primary ADT used to manage backend hosts in SLB.

---

## **🧱 Fields**

| Field        | Type            | Description |
|--------------|-----------------|-------------|
| `Current`    | `*HostListNode` | Pointer to the current node in rotation |
| `HostCount`  | `int`           | Number of hosts in the list |
| `Mu`         | `sync.Mutex`    | Protects the list structure for thread-safe operations |

---

## **📌 Behavior Overview**

### ✔ Circular singly linked list  
Every node points to the next host, and the last node loops back to the first.

### ✔ Insert after the current node  
Ensures consistent rotation order.

### ✔ Delete the node after the current node  
Used for removing unhealthy or overloaded hosts.

### ✔ Move to next host  
Advances the round-robin pointer and returns the next host.

### ✔ Next usable host (`NextUsable`)  
Iterates over the list until it finds a host that:

- Is marked active (`HostState = true`)  
- Has remaining capacity (`HostLoad < HostCapacity`)

If no usable hosts are found, it returns an error.

---

## **Thread-Safety**

All operations that modify or traverse the list (`Insert`, `DeleteNext`, `Next`, `NextUsable`, `CurrentHost`) acquire a **mutex lock**, ensuring safe concurrent access.

Additionally, each `HostData` has its own mutex for safely incrementing or decrementing `HostLoad`.

---

## **Source**

```go
package hostlist

import (
    "errors"
    "sync"
)

// HostList represents a thread-safe circular singly-linked list of hosts.
type HostList struct {
    Current   *HostListNode
    HostCount int
    Mu        sync.Mutex
}

// Insert adds a new host node after the current node.
func (hl *HostList) Insert(dt *HostData) {
    newNode := &HostListNode{Data: dt}
    hl.Mu.Lock()
    defer hl.Mu.Unlock()

    if hl.Current == nil {
        newNode.NextHost = newNode
        hl.Current = newNode
        hl.HostCount = 1
        return
    }

    newNode.NextHost = hl.Current.NextHost
    hl.Current.NextHost = newNode
    hl.HostCount++
}

// DeleteNext removes the node immediately after the current node.
func (hl *HostList) DeleteNext() {
    hl.Mu.Lock()
    defer hl.Mu.Unlock()
    
    if hl.Current == nil {
        return
    }

    next := hl.Current.NextHost
    if next == hl.Current {
        hl.Current = nil
        hl.HostCount = 0
        return
    }

    hl.Current.NextHost = next.NextHost
    hl.HostCount--
}

// Next advances the round-robin pointer and returns the next host’s data.
func (hl *HostList) Next() *HostData {
    hl.Mu.Lock()
    defer hl.Mu.Unlock()

    if hl.Current == nil {
        return nil
    }

    hl.Current = hl.Current.NextHost
    return hl.Current.Data
}

// NextUsable returns the next host that is active and has capacity.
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

// CurrentHost returns the data stored in the current node.
func (hl *HostList) CurrentHost() *HostData {
    hl.Mu.Lock()
    defer hl.Mu.Unlock()

    if hl.Current == nil {
        return nil
    }
    return hl.Current.Data
}
```
[Back](../README)
[Previous](./HostListNode.md)
[Next](./SLB.md)