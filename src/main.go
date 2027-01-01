package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
)

func main() {
	ASCIIloader()
	Separator()

	mode, pseudo, token := setVarEnvs()
	Separator()

	url := setURL(mode, pseudo, token)
	Separator()

	repositories := getRepositories(url, token)
	var wg sync.WaitGroup
	wg.Add(1)
	go writeCSV(pseudo, repositories, &wg)

	slots := make(chan struct{}, 4) // limit parallel clones and API calls
	for _, repo := range repositories {
		wg.Add(1)
		slots <- struct{}{}
		fmt.Printf("Cloning %s...\n", repo.Name)
		go func() {
			defer func() { <-slots }()
			cloneAndPullRepo(pseudo, repo, token, &wg)
		}()
	}
	wg.Wait()
	Separator()

	zipRepositoriesFolder(pseudo)
	Separator()

	fmt.Printf("All repositories have been cloned.\n")
	Separator()

	downloadPath := "/download"
	fiberApp := fiber.New()
	fiberApp.Get(downloadPath, func(c *fiber.Ctx) error {
		return c.Download(fmt.Sprintf("../assets/%s.zip", pseudo))
	})
	fmt.Printf("Exposing the zip to be download at path: %s\n", downloadPath)
	log.Fatal(fiberApp.Listen(listenAddress()))
}

// listenAddress keeps the download server on the local machine unless
// LISTEN_ADDR says otherwise: it serves the archive without authentication.
func listenAddress() string {
	// .env values loaded by make can carry quotes and trailing spaces
	addr := strings.Trim(strings.TrimSpace(os.Getenv("LISTEN_ADDR")), "\"'")
	if addr == "" {
		return "127.0.0.1:3000"
	}
	return addr
}
