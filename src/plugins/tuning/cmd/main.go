package main

import (
	"log"

	"github.com/suvarshachennareddy/minicni/common/types"
	"github.com/suvarshachennareddy/minicni/plugins/internal/skel"
	"github.com/suvarshachennareddy/minicni/plugins/tuning/internal"
)

func main() {
	cniArgs, err := skel.GetArgs()
	if err != nil {
		log.Fatalf("could not get args: %v", err)
	}

	switch cniArgs.CniCmd {
	case types.CNIAdd:
		err = internal.HandleAdd(cniArgs)
	case types.CNIDel:
		err = internal.HandleDel(cniArgs)
	case types.CNICheck:
		err = internal.HandleCheck(cniArgs)
	default:
		log.Fatalf("unsupported cni command: %v", cniArgs.CniCmd)
	}

	if err != nil {
		log.Fatalf("could not handle %s for (%s, %s): %v", cniArgs.CniCmd, cniArgs.CniIfname, cniArgs.CniNetNs, err)
	}
}
