package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/suvarshachennareddy/minicni/common/types"
)

type attachmentState struct {
	Mac    string            `json:"mac,omitempty"`
	Sysctl map[string]string `json:"sysctl"`
}

type tuningState struct {
	OriginalVals map[types.AttachmentKey]attachmentState `json:"originalVals"`
	NewVals      map[types.AttachmentKey]attachmentState `json:"newVals"`
}

func getTuningStateFilePath(netName string) string {
	return filepath.Join(os.TempDir(), netName, "tuningstate.json")
}

func readStateFile(stateFile *os.File) (*tuningState, error) {
	tuningState := &tuningState{
		OriginalVals: make(map[types.AttachmentKey]attachmentState),
		NewVals:      make(map[types.AttachmentKey]attachmentState),
	}

	content, err := io.ReadAll(stateFile)
	if err != nil {
		return nil, fmt.Errorf("could not read state file: %v", err)
	}

	if len(content) > 0 {
		err = json.Unmarshal(content, tuningState)
		if err != nil {
			return nil, fmt.Errorf("could not unmarshal state file contents: %v", err)
		}
	}

	return tuningState, nil
}

func updateStateFile(
	stateFile *os.File,
	state *tuningState,
) error {
	bytes, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("could not marshal state: %v", err)
	}

	err = stateFile.Truncate(0)
	if err != nil {
		return fmt.Errorf("could not truncate state file: %v", err)
	}

	_, err = stateFile.Seek(0, 0)
	if err != nil {
		return fmt.Errorf("could not seek state file: %v", err)
	}

	_, err = stateFile.Write(bytes)
	if err != nil {
		return fmt.Errorf("could not update state: %v", err)
	}

	return nil
}
