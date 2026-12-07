package update

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"see/internals/utils"
)

func UpdateForUser(currentVersion string) {

	latestVersion, err := utils.CheckNewVersion()
	if err != nil {
		log.Fatal("Failed to fetch latest version: ", err)
	}

	if latestVersion == currentVersion {
		fmt.Println("see is running the latest version!")
		return
	}

	fmt.Println("Latest Version: ", latestVersion)
	fmt.Println("Current Version: ", currentVersion)

	const url = "https://raw.githubusercontent.com/jcf-junior/see/refs/heads/main/install.sh"

	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer res.Body.Close()

	installScript, err := os.Create("/tmp/see_install.sh")
	if err != nil {
		log.Fatal(err)
	}

	_, err = io.Copy(installScript, res.Body)
	if err != nil {
		log.Fatal(err)
	}

	err = installScript.Close()
	if err != nil {
		log.Fatal(err)
	}

	installCmd := exec.Command("sh", "/tmp/see_install.sh")
	installCmd.Stdout = os.Stdout
	installCmd.Stderr = os.Stderr
	installCmd.Stdin = os.Stdin
	
	err = installCmd.Run()
	if err != nil {
		log.Fatal(err)
	}
	
	
	err = os.Remove("/tmp/see_install.sh")
	if err != nil {
		fmt.Println("Remove failed")
		log.Fatal(err)
	}
}