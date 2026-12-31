package engines

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tuxounet/k2-sdk/system"
)

var containerIDPattern = regexp.MustCompile(`\b[0-9a-f]{64}\b`)

func (e *PodmanEngine) withPodmanCliCmd(args ...string) *system.CmdCall {
	log := e.logger.CreateSubLogger("exec")
	cmdCall := system.NewCmdCall(log, "podman", args...)

	runDir := e.service.GetKernel().GetRunDirectory()
	cmdCall.Cwd = &runDir
	return cmdCall
}

func (e *PodmanEngine) listContainers() ([]*listPodmanContainerOutput, error) {

	out, err := system.JsonCommandOutput[[]map[string]any](e.withPodmanCliCmd("ps", "--all", "--format", "json"))
	if err != nil {
		e.logger.ErrorF("%s provider listContainers failed: %s", e.Name, err)
		return nil, err
	}

	ret := []*listPodmanContainerOutput{}

	for _, container := range out {
		id, _ := container["Id"].(string)
		image, _ := container["Image"].(string)
		state, _ := container["State"].(string)
		names, _ := container["Names"].([]any)
		ret = append(ret, &listPodmanContainerOutput{
			ID:    id,
			Image: image,
			State: state,
			Names: names,
		})

	}

	return ret, nil

}

type listPodmanContainerOutput struct {
	ID    string        `json:"ID"`
	Image string        `json:"Image"`
	State string        `json:"State"`
	Names []interface{} `json:"Names"`
}

func (e *PodmanEngine) killRootlessPort() {
	processName := "rootlessport"
	e.logger.TraceF("trying killing process: %s", processName)
	killCmd := system.NewCmdCall(e.logger, "pkill", "-f", processName)

	err := system.OsExec(killCmd)
	if err != nil {
		e.logger.WarnF("Failed to kill process %s: %s", processName, err)
	}

}

// parseOrphanCrunPIDs extracts PIDs of crun processes reparented to init (PPID 1)
// whose 64-char container ID is not currently in the running containers set.
func parseOrphanCrunPIDs(psOutput string, runningIDs map[string]struct{}) []int {
	var orphans []int
	for _, rawLine := range strings.Split(psOutput, "\n") {
		fields := strings.Fields(rawLine)
		if len(fields) < 3 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid <= 1 {
			continue
		}
		ppid, err := strconv.Atoi(fields[1])
		if err != nil || ppid != 1 {
			continue
		}
		if filepath.Base(fields[2]) != "crun" {
			continue
		}
		argsLine := strings.Join(fields[2:], " ")
		cid := containerIDPattern.FindString(argsLine)
		if cid == "" {
			continue
		}
		if _, isRunning := runningIDs[cid]; isRunning {
			continue
		}
		orphans = append(orphans, pid)
	}
	return orphans
}

// cleanupOrphanCrun terminates orphan crun processes (PPID 1) left behind by
// interrupted container stops/restarts so they do not hold published ports.
func (e *PodmanEngine) cleanupOrphanCrun() {
	containers, err := e.listContainers()
	if err != nil {
		e.logger.WarnF("Skipping orphan crun cleanup, listContainers failed: %s", err)
		return
	}

	runningIDs := make(map[string]struct{}, len(containers))
	for _, c := range containers {
		if strings.EqualFold(c.State, "running") {
			runningIDs[c.ID] = struct{}{}
		}
	}

	psCmd := system.NewCmdCall(e.logger.CreateSubLogger("ps"), "ps", "-eo", "pid=,ppid=,args=")
	psOut, err := system.RawCommandOutput(psCmd)
	if err != nil {
		e.logger.WarnF("Skipping orphan crun cleanup, ps failed: %s", err)
		return
	}

	orphans := parseOrphanCrunPIDs(psOut, runningIDs)
	for _, pid := range orphans {
		pidStr := fmt.Sprintf("%d", pid)
		e.logger.WarnF("Killing orphan crun process pid=%d", pid)
		_ = system.OsExec(system.NewCmdCall(e.logger, "kill", "-TERM", pidStr))
		time.Sleep(500 * time.Millisecond)
		if err := system.OsExec(system.NewCmdCall(e.logger, "kill", "-0", pidStr)); err == nil {
			_ = system.OsExec(system.NewCmdCall(e.logger, "kill", "-KILL", pidStr))
		}
	}
}

// isStuckPodmanState reports whether a Podman container state indicates a
// wedged lifecycle transition (e.g. left behind after a systemd SIGKILL during
// stop) that prevents `podman start` / `podman_container` from converging.
func isStuckPodmanState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "stopping", "removing", "dead", "unknown":
		return true
	default:
		return false
	}
}

// cleanupStuckContainers force-removes Podman containers wedged in transitional
// or broken states before `start.yaml` runs so they can be cleanly recreated.
func (e *PodmanEngine) cleanupStuckContainers() {
	containers, err := e.listContainers()
	if err != nil {
		e.logger.WarnF("Skipping stuck container cleanup, listContainers failed: %s", err)
		return
	}

	for _, c := range containers {
		if !isStuckPodmanState(c.State) {
			continue
		}
		target := c.ID
		if target == "" {
			continue
		}
		e.logger.WarnF("Force-removing stuck podman container id=%s state=%s names=%v", target, c.State, c.Names)
		if err := system.OsExec(e.withPodmanCliCmd("rm", "-f", target)); err != nil {
			e.logger.WarnF("Failed to force-remove stuck container %s: %s", target, err)
		}
	}
}
