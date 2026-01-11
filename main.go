package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"github.com/rivo/tview"
)

type StatusData struct {
	CommandLine string `json:"cmdline"`
	Name string `json:"name"`
	State string `json:"state"`
	Pid int  `json:"pid"`
	Ppid int `json:"ppid"`
	Uid int `json:"uid"`
	Guid int `"json:guid"`
}

func ReplaceNulls(data []byte){
	for i := range data {
			if data[i] == 0x00 {
				data[i] = byte(' ')
		}
	}
}

func ParseStatus(data []byte) StatusData {
	StrData := string(data)
	lines := strings.Split(StrData,"\n")
	status := StatusData{}
	status.Name = strings.TrimSpace(strings.Split(lines[0],":")[1])
	status.State = strings.TrimSpace(strings.Split(lines[2],":")[1])

	uid,err := strconv.Atoi(strings.Split(strings.TrimSpace(strings.Split(lines[8],":")[1]),"\t")[0])
	if err != nil {
		panic(err)
	}
	guid,err := strconv.Atoi(strings.Split(strings.TrimSpace(strings.Split(lines[9],":")[1]),"\t")[0])
	if err != nil {
		panic(err)
	}
	pid,err := strconv.Atoi(strings.TrimSpace(strings.Split(lines[5],":")[1]))
	if err != nil {
		panic(err)
	}
	ppid,err := strconv.Atoi(strings.TrimSpace(strings.Split(lines[6],":")[1]))
	if err != nil {
		panic(err)
	}
	status.Uid = uid
	status.Guid = guid
	status.Pid = pid
	status.Ppid = ppid
	return status
}

func main(){
	if len(os.Args) < 2 {
		fmt.Printf("%s <name>\n",os.Args[0])
		os.Exit(0)
	}
	targetProcess := os.Args[1]

	procs := make([]StatusData,0)
	items, err := os.ReadDir("/proc")
	if err != nil {
		panic(err)
	}
	for _, i := range items {
			if !i.IsDir() {
				continue
		}
		dirName := i.Name()
		pid, err := strconv.Atoi(dirName)
		if err != nil {
			continue
		}
		status:= fmt.Sprintf("/proc/%d/status",pid)
		stat, err := os.ReadFile(status)
		if err != nil {
			continue
		}
		info := ParseStatus(stat)


		path := fmt.Sprintf("/proc/%d/cmdline",pid)
		cmdline, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if len(cmdline) == 0 { 
			continue
		}
		ReplaceNulls(cmdline)
		info.CommandLine = string(cmdline)
		if strings.Contains(info.CommandLine,targetProcess) && 
		!strings.Contains(info.CommandLine,"gkill") {
			procs = append(procs, info)
		}
	}

	switch len(procs){
	case 0:
		fmt.Println("No Process")
		return
	case 1:
		err := syscall.Kill(procs[0].Pid,syscall.SIGKILL)
		if err != nil {
			panic(err)
		}
		fmt.Printf("Killed %s %d\n",procs[0].Name, procs[0].Pid)
		return
	default:
		app := tview.NewApplication()
		list := tview.NewList()
		for _, t := range procs {
		  jsonProc , err := json.Marshal(t)
			if err != nil {
				panic(err)
			}

			identity := string(jsonProc)
			list.AddItem(t.Name, identity ,0, func() {
				var process StatusData
				err := json.Unmarshal([]byte(identity),&process)
				if err != nil {
					panic(err)
				}
				err = syscall.Kill(process.Pid,syscall.SIGKILL)
				if err != nil {
					panic(err)
				}
			  app.Stop()
				fmt.Printf("Killed %s %d\n",procs[0].Name, procs[0].Pid)
			})
		} // END LOOP

		list.AddItem("Quit","",'q', func(){
			app.Stop()
		})

		if err := app.SetRoot(list,true).EnableMouse(false).Run(); err != nil {
			panic(err)
		}

	}
}
