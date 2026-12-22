// Package mqtt connects the backend to the broker: it receives the done
// events that panels publish and turns each one into at most one stored
// completion, and an undo event cancels the latest one (task state and MQTT
// contract, AD-017).
package mqtt
