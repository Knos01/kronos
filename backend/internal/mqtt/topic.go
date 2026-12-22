package mqtt

import (
	"strings"

	"github.com/Knos01/kronos/backend/internal/domain"
)

// DoneTopicFilter and UndoTopicFilter match the events of every task.
const (
	DoneTopicFilter = "home/task/+" + doneSuffix
	UndoTopicFilter = "home/task/+" + undoSuffix
)

const (
	taskPrefix = "home/task/"
	doneSuffix = "/done"
	undoSuffix = "/undo"
)

// TaskIDFromDoneTopic returns the task ID in a topic of the form
// home/task/{id}/done, and false if the topic has any other form.
func TaskIDFromDoneTopic(topic string) (string, bool) { return taskID(topic, doneSuffix) }

// TaskIDFromUndoTopic does the same for home/task/{id}/undo.
func TaskIDFromUndoTopic(topic string) (string, bool) { return taskID(topic, undoSuffix) }

func taskID(topic, suffix string) (string, bool) {
	rest, hasPrefix := strings.CutPrefix(topic, taskPrefix)
	id, hasSuffix := strings.CutSuffix(rest, suffix)
	if !hasPrefix || !hasSuffix || !domain.ValidTaskID(id) {
		return "", false
	}
	return id, true
}
