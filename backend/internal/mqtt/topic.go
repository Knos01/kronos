package mqtt

import (
	"regexp"
	"strings"
)

// DoneTopicFilter matches the done events of every task.
const DoneTopicFilter = "home/task/+/done"

// taskIDPattern is the task ID format of the task state and MQTT contract.
var taskIDPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// TaskIDFromDoneTopic returns the task ID in a topic of the form
// home/task/{id}/done, and false if the topic has any other form.
func TaskIDFromDoneTopic(topic string) (string, bool) {
	levels := strings.Split(topic, "/")
	if len(levels) != 4 || levels[0] != "home" || levels[1] != "task" || levels[3] != "done" {
		return "", false
	}
	if !taskIDPattern.MatchString(levels[2]) {
		return "", false
	}
	return levels[2], true
}
