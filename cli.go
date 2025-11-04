package main

import (
	"os/exec"
	"strings"
)

func getApps() []string {
	byte_out, _ := exec.Command("flatpak", "list", "--app").Output()

	out := string(byte_out)

	temp := strings.Split(out, "\n")

	var end []string

	for i := 0; i < len(temp) - 1; i++ {
		end = append(end, strings.Fields(temp[i])[0])
	}


	return end

}

func getCmds() []string {
	byte_out, _ := exec.Command("flatpak", "list", "--app").Output()

	out := string(byte_out)

	temp := strings.Split(out, "\n")

	var end []string

	for i := 0; i < len(temp) - 1; i++ {
		cmd := strings.Fields(temp[i])[1]
		if(!strings.Contains(cmd, ".")){
			cmd = strings.Fields(temp[i])[2]
		}
		end = append(end, cmd)
	}

	return end
}

