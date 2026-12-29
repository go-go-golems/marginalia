// Package comments is the answering side: read the comments that were left in the
// browser, and answer them. It works on the comments' file and needs no server.
//
// Notes that people wrote to themselves are left out: they are private.
package comments

import (
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/spf13/cobra"
)

func NewGroup() (*cobra.Command, error) {
	g := &cobra.Command{Use: "comments", Short: "Read the comments and answer them"}
	return g, common.Add(g, newList(), newWait(), newPending(), newShow(), newReply(), newAsk(), newResolve())
}
