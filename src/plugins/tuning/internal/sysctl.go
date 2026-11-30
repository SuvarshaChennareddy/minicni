package internal

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/suvarshachennareddy/minicni/common/netns"
	"github.com/suvarshachennareddy/minicni/plugins/internal/skel"
)

func parseSysctl(sysctl string, ifname string) string {
	sysctl = strings.Replace(sysctl, "IFNAME", ifname, -1)
	return "/proc/sys/" + strings.Replace(sysctl, ".", "/", -1)
}

// changeSysctls changes network sysctls and returns their original values
func changeSysctls(cniArgs *skel.CmdArgs, sysctls map[string]string) (map[string]string, error) {
	origSysctls := make(map[string]string, 0)

	err := netns.NetNsExecute(cniArgs.CniNetNs, func(_ string) error {
		var innerErr error

		for sysctl, val := range sysctls {
			sysctlPath := parseSysctl(sysctl, cniArgs.CniIfname)

			sysctlFile, err := os.OpenFile(sysctlPath, os.O_RDWR, 0666)
			if err != nil {
				if !errors.Is(err, os.ErrNotExist) {
					innerErr = errors.Join(innerErr, fmt.Errorf("could not open sysctl file %s: %v", sysctlPath, err))
				}

				continue
			}

			origVal, sysctlErr := changeSyctl(sysctlFile, val)
			if sysctlErr != nil {
				innerErr = errors.Join(innerErr, sysctlErr)
			}

			if origVal != "" {
				origSysctls[sysctl] = origVal
			}

			closeErr := sysctlFile.Close()
			if closeErr != nil {
				log.Printf("failed to close sysctl file: %v", sysctlPath)
			}
		}

		return innerErr
	})

	return origSysctls, err
}

func changeSyctl(sysctlFile *os.File, newVal string) (string, error) {
	var origValBytes []byte
	origValBytes, err := io.ReadAll(sysctlFile)
	if err != nil {
		return "", fmt.Errorf("could not read sysctl file: %v", err)
	}

	// excluding \n
	origVal := strings.TrimRight(string(origValBytes), "\n")

	err = sysctlFile.Truncate(0)
	if err != nil {
		return origVal, fmt.Errorf("could not truncate sysctl file: %v", err)
	}

	_, err = sysctlFile.Seek(0, 0)
	if err != nil {
		return origVal, fmt.Errorf("could not seek sysctl file: %v", err)
	}

	_, err = sysctlFile.WriteString(newVal)
	if err != nil {
		return origVal, fmt.Errorf("could not modify sysctl file: %v", err)
	}

	return origVal, nil
}

func checkSysctls(
	cniArgs *skel.CmdArgs,
	givenVals map[string]string,
	origVals, newVals attachmentState,
) error {
	err := netns.NetNsExecute(cniArgs.CniNetNs, func(_ string) error {
		var innerErr error

		for sysctl, val := range givenVals {
			if newVals.Sysctl[sysctl] != val {
				innerErr = errors.Join(innerErr, fmt.Errorf("new %v sysctl value %v in state file does not match expected value: %v", sysctl, newVals.Sysctl[sysctl], val))
			}

			if origVals.Sysctl[sysctl] == "" {
				innerErr = errors.Join(innerErr, fmt.Errorf("could not find original %v sysctl value in state file", sysctl))
			}

			sysctlPath := parseSysctl(sysctl, cniArgs.CniIfname)

			sysctlFile, err := os.OpenFile(sysctlPath, os.O_RDONLY, 0666)
			if err != nil {
				innerErr = errors.Join(innerErr, fmt.Errorf("could not open sysctl file %s: %v", sysctlPath, err))
				continue
			}

			sysctrlErr := checkSysctl(sysctlFile, val)
			if sysctrlErr != nil {
				innerErr = errors.Join(innerErr, sysctrlErr)
			}

			closeErr := sysctlFile.Close()
			if closeErr != nil {
				log.Printf("failed to close sysctl file: %v", sysctlPath)
			}
		}

		return innerErr
	})

	return err
}

func checkSysctl(sysctlFile *os.File, givenVal string) error {
	var valBytes []byte
	valBytes, err := io.ReadAll(sysctlFile)
	if err != nil {
		return fmt.Errorf("could not read sysctl file: %v", err)
	}

	// excluding \n
	val := strings.TrimRight(string(valBytes), "\n")

	if val != givenVal {
		return fmt.Errorf("sysctl value found: %v, expected: %v", val, givenVal)
	}

	return nil
}
