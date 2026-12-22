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
	taskPrefix  = "home/task/"
	doneSuffix  = "/done"
	undoSuffix  = "/undo"
	stateSuffix = "/state"
)

// BackendStatusTopic says, retained, whether the backend is running, so the
// panel can show that its colours may be old (OD-029).
const BackendStatusTopic = "home/device/backend/status"

// The payloads of BackendStatusTopic.
const (
	statusOnline  = "online"
	statusOffline = "offline"
)

func stateTopic(taskID string) string { return taskPrefix + taskID + stateSuffix }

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
