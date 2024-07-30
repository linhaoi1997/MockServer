package utils

import (
	"fmt"
	pq "github.com/emirpasic/gods/queues/priorityqueue"
	"github.com/emirpasic/gods/utils"
	"github.com/mitchellh/mapstructure"
	log "github.com/sirupsen/logrus"
)

const (
	ChangeHeader   = "ChangeHeader"
	ChangeJSONPath = "ChangeJSONPath"
	Drop           = "Drop"
	Delay          = "Delay"
)

// Element is an entry in the priority queue
type ChangeRule struct {
	Name     string
	Key      string
	Value    string
	Priority int
}

func (e *ChangeRule) ToString() string {
	return fmt.Sprintf("%s-%s-%s-%v", e.Name, e.Key, e.Value, e.Priority)
}

func byPriority(a, b interface{}) int {
	priorityA := a.(ChangeRule).Priority
	priorityB := b.(ChangeRule).Priority
	return -utils.IntComparator(priorityA, priorityB) // "-" descending order
}

type RulesSet struct {
	Queue   *pq.Queue
	Name    string
	RuleMap map[string]ChangeRule
}

func NewRulesSet(name string) *RulesSet {
	queue := pq.NewWith(byPriority)
	return &RulesSet{
		Queue:   queue,
		Name:    name,
		RuleMap: make(map[string]ChangeRule),
	}
}

func (ruleSet *RulesSet) Values() []ChangeRule {
	values := ruleSet.Queue.Values()
	result := make([]ChangeRule, 4)
	_ = mapstructure.Decode(values, &result)
	return result
}

func (ruleSet *RulesSet) Add(ele ChangeRule) {
	_, ok := ruleSet.RuleMap[ele.ToString()]
	if ok {
		log.Error(fmt.Sprintf("rule %s already exists in %s", ele.ToString(), ruleSet.Name))
		return
	}
	ruleSet.RuleMap[ele.ToString()] = ele
	ruleSet.Queue.Enqueue(ele)
}

func (ruleSet *RulesSet) Delete(ele ChangeRule) {
	_, ok := ruleSet.RuleMap[ele.ToString()]
	if !ok {
		log.Error(fmt.Sprintf("rule %s not exist in %s", ele.ToString(), ruleSet.Name))
		return
	}
	delete(ruleSet.RuleMap, ele.ToString())
	ruleSet.Queue.Clear()

	for _, ele := range ruleSet.RuleMap {
		ruleSet.Queue.Enqueue(ele)
	}

}

func Test() {
	a := ChangeRule{Name: "a", Priority: 1}
	b := ChangeRule{Name: "b", Priority: 2}
	c := ChangeRule{Name: "c", Priority: 3}

	ruleSet := NewRulesSet("test")

	ruleSet.Add(a)
	log.Info(ruleSet.Values())
	ruleSet.Add(b)
	log.Info(ruleSet.Values())
	ruleSet.Add(c)
	log.Info(ruleSet.Values())

	ruleSet.Delete(b)
	log.Info(ruleSet.Values())
	ruleSet.Delete(c)
	log.Info(ruleSet.Values())

	//queue := pq.NewWith(byPriority) // empty
	//queue.Enqueue(a)                // {a 1}
	//queue.Enqueue(c)                // {c 3}, {a 1}
	//queue.Enqueue(b)                // {c 3}, {b 2}, {a 1}
	//values := queue.Values()        // [{c 3} {b 2} {a 1}]

	//Contain
	//_, _ = queue.Peek()             // {c 3} true
	//_, _ = queue.Dequeue()          // {c 3} true
	//_, _ = queue.Dequeue()          // {b 2} true
	//_, _ = queue.Dequeue()          // {a 1} true
	//_, _ = queue.Dequeue()          // <nil> false (nothing to dequeue)
	//queue.Clear()                   // empty
	//_ = queue.Empty()               // true
	//_ = queue.Size()                // 0
}
