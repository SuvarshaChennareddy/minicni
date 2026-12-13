package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/suvarshachennareddy/minicni/common/fileutils"
	"github.com/suvarshachennareddy/minicni/common/types"
	"github.com/suvarshachennareddy/minicni/plugins/internal/skel"
)

func HandleAdd(cniArgs *skel.CmdArgs) error {
	conf, err := parseConfig(cniArgs.StdinData)
	if err != nil {
		return fmt.Errorf("could not parse config: %v", err)
	}

	tuningStateFilePath := getTuningStateFilePath(conf.Name)

	err = os.MkdirAll(filepath.Dir(tuningStateFilePath), 0755)
	if err != nil {
		return fmt.Errorf("could not create state file dir %s: %v", tuningStateFilePath, err)
	}

	stateFile, err := os.OpenFile(tuningStateFilePath, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return fmt.Errorf("could not open state file %s: %v", tuningStateFilePath, err)
	}
	defer stateFile.Close()

	fileutils.LockFile(stateFile)
	defer fileutils.UnlockFile(stateFile)

	origVals := attachmentState{}
	newVals := attachmentState{}

	if val, found := conf.RuntimeConfig["mac"]; found {
		valString, ok := val.(string)
		if !ok {
			return fmt.Errorf("mac address provided is of type %v", reflect.TypeOf(val))
		}

		origVals.Mac, err = changeMacAddress(cniArgs, valString)
		if err != nil {
			return err
		}

		newVals.Mac = valString
	}

	origVals.Sysctl, err = changeSysctls(cniArgs, conf.Sysctl)
	if err != nil {
		return err
	}

	newVals.Sysctl = conf.Sysctl

	state, err := readStateFile(stateFile)
	if err != nil {
		return fmt.Errorf("could not read contents of state file %s: %v", state, err)
	}

	attachmentKey := types.AttachmentKey{
		ContainerID: cniArgs.CniContainerId,
		IfName:      cniArgs.CniIfname,
	}

	state.OriginalVals[attachmentKey] = origVals
	state.NewVals[attachmentKey] = newVals

	err = updateStateFile(stateFile, state)
	if err != nil {
		return fmt.Errorf("could not update state file %s: %v", state, err)
	}

	result := conf.PrevResult
	for i := range result.Interfaces {
		if result.Interfaces[i].Sandbox == cniArgs.CniNetNs {
			result.Interfaces[i].Mac = origVals.Mac
		}
	}

	err = json.NewEncoder(os.Stdout).Encode(result)
	if err != nil {
		return fmt.Errorf("could not write result to stdout: %v", err)
	}

	return nil
}

func HandleDel(cniArgs *skel.CmdArgs) error {
	conf, err := parseConfig(cniArgs.StdinData)
	if err != nil {
		return fmt.Errorf("could not parse config: %v", err)
	}

	tuningStateFilePath := getTuningStateFilePath(conf.Name)

	stateFile, err := os.OpenFile(tuningStateFilePath, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("could not open state file %s: %v", tuningStateFilePath, err)
	}
	defer stateFile.Close()

	fileutils.LockFile(stateFile)
	defer fileutils.UnlockFile(stateFile)

	state, err := readStateFile(stateFile)
	if err != nil {
		return fmt.Errorf("could not read contents of state file %s: %v", state, err)
	}

	attachmentKey := types.AttachmentKey{
		ContainerID: cniArgs.CniContainerId,
		IfName:      cniArgs.CniIfname,
	}

	origVals := state.OriginalVals[attachmentKey]

	if origVals.Mac != "" {
		_, err = changeMacAddress(cniArgs, origVals.Mac)
		if err != nil {
			return err
		}
	}

	_, err = changeSysctls(cniArgs, origVals.Sysctl)
	if err != nil {
		return err
	}

	delete(state.OriginalVals, attachmentKey)
	delete(state.NewVals, attachmentKey)

	err = updateStateFile(stateFile, state)
	if err != nil {
		return fmt.Errorf("could not update state file %s: %v", state, err)
	}

	return nil
}

func HandleCheck(cniArgs *skel.CmdArgs) error {
	conf, err := parseConfig(cniArgs.StdinData)
	if err != nil {
		return fmt.Errorf("could not parse config: %v", err)
	}

	tuningStateFilePath := getTuningStateFilePath(conf.Name)

	stateFile, err := os.OpenFile(tuningStateFilePath, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return fmt.Errorf("could not open state file %s: %v", tuningStateFilePath, err)
	}
	defer stateFile.Close()

	fileutils.LockFile(stateFile)
	defer fileutils.UnlockFile(stateFile)

	state, err := readStateFile(stateFile)
	if err != nil {
		return fmt.Errorf("could not read contents of state file %s: %v", state, err)
	}

	attachmentKey := types.AttachmentKey{
		ContainerID: cniArgs.CniContainerId,
		IfName:      cniArgs.CniIfname,
	}

	origVals, found := state.OriginalVals[attachmentKey]
	if !found {
		return fmt.Errorf("could not find original state in state file")
	}

	newVals, found := state.NewVals[attachmentKey]
	if !found {
		return fmt.Errorf("could not find new state in state file")
	}

	if _, found := conf.RuntimeConfig["mac"]; found {
		if newVals.Mac == "" {
			return fmt.Errorf("could not find new MAC address in state file")
		}

		if origVals.Mac == "" {
			return fmt.Errorf("could not find original MAC address in state file")
		}

		for i := range conf.PrevResult.Interfaces {
			if conf.PrevResult.Interfaces[i].Sandbox != cniArgs.CniNetNs {
				continue
			}

			if conf.PrevResult.Interfaces[i].Name != cniArgs.CniIfname {
				continue
			}

			err = checkMacAddress(cniArgs, conf.PrevResult.Interfaces[i].Mac)
			if err != nil {
				return err
			}
		}
	}

	err = checkSysctls(cniArgs, conf.Sysctl, origVals, newVals)
	if err != nil {
		return err
	}

	return nil
}
