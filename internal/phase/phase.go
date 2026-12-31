// Package phase names what a main session does after its turn. It is apart so that the art doesn't need the transcripts.
package phase

const (
	WaitingForYou    = "waiting for you"
	WaitingForAgents = "waiting for agents"
	NeedsAnswer      = "needs your answer"       // stopped halfway, to ask something
	StillNeedsAnswer = "still needs your answer" // and nobody came
)
