package scanner

import (
	"hash/fnv"
	"sort"
	"sync"
)

// aggregator accumulates folder sizes during a deep scan so the largest
// folders can be reported. Only folders up to trackDepth below a root get
// their own node; deeper content is attributed to the nearest tracked one.
type aggregator struct {
	shards [64]aggShard
}

type aggShard struct {
	mu    sync.Mutex
	nodes map[string]*aggNode
}

type aggNode struct {
	path     string
	parent   string
	depth    int
	root     bool
	own      int64
	total    int64
	reported int64 // bytes in descendants that are reported separately
	isLarge  bool
}

func newAggregator() *aggregator {
	a := &aggregator{}
	for i := range a.shards {
		a.shards[i].nodes = map[string]*aggNode{}
	}
	return a
}

func (a *aggregator) shard(p string) *aggShard {
	h := fnv.New32a()
	_, _ = h.Write([]byte(p))
	return &a.shards[h.Sum32()%uint32(len(a.shards))]
}

func (a *aggregator) register(path, parent string, depth int, root bool) {
	sh := a.shard(path)
	sh.mu.Lock()
	if _, ok := sh.nodes[path]; !ok {
		sh.nodes[path] = &aggNode{path: path, parent: parent, depth: depth, root: root}
	}
	sh.mu.Unlock()
}

func (a *aggregator) addOwn(path string, n int64) {
	if n == 0 {
		return
	}
	sh := a.shard(path)
	sh.mu.Lock()
	if node, ok := sh.nodes[path]; ok {
		node.own += n
	}
	sh.mu.Unlock()
}

// large returns folders whose size, minus large subfolders already
// reported, is still at least threshold. Results are sorted by size.
func (a *aggregator) large(threshold int64) []*aggNode {
	all := map[string]*aggNode{}
	for i := range a.shards {
		for k, v := range a.shards[i].nodes {
			all[k] = v
		}
	}
	nodes := make([]*aggNode, 0, len(all))
	for _, n := range all {
		n.total = n.own
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].depth > nodes[j].depth })
	var out []*aggNode
	for _, n := range nodes {
		if !n.root && n.total >= threshold && n.total-n.reported >= threshold {
			n.isLarge = true
			out = append(out, n)
		}
		if p, ok := all[n.parent]; ok && n.parent != "" {
			p.total += n.total
			if n.isLarge {
				p.reported += n.total
			} else {
				p.reported += n.reported
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].total > out[j].total })
	if len(out) > 200 {
		out = out[:200]
	}
	return out
}
