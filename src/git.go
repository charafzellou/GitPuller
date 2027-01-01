package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

func setURL(mode string, pseudo string, token string) string {
	url := fmt.Sprintf("https://api.github.com/%s/%s/repos?type=owner&sort=updated&per_page=100", mode, pseudo)
	if mode == "orgs" {
		url = fmt.Sprintf("https://api.github.com/orgs/%s/repos?type=all&sort=updated&per_page=100", pseudo)
	}

	if token == "" {
		fmt.Printf("No Personal Access Token was provided, so only public repositories will be cloned.\n")
	} else if mode == "users" && isTokenOwner(pseudo, token) {
		// /users/{name}/repos never lists private repositories
		url = "https://api.github.com/user/repos?affiliation=owner&sort=updated&per_page=100"
	}
	fmt.Printf("URL for Repositories : %s\n", url)
	return url
}

func isTokenOwner(pseudo string, token string) bool {
	var user struct {
		Login string `json:"login"`
	}
	getJSON("https://api.github.com/user", token, &user)
	return strings.EqualFold(user.Login, pseudo)
}

// getJSON decodes one API response into result and returns the URL of the
// next page, or "" on the last one.
func getJSON(url string, token string, result any) string {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("[getJSON] http.NewRequest() failed due to the following reason: ", err)
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("[getJSON] client.Do() failed due to the following reason: ", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("[getJSON] HTTP error: %d for %s", resp.StatusCode, url)
	}

	err = json.NewDecoder(resp.Body).Decode(result)
	if err != nil {
		log.Fatalf("[getJSON] Error decoding the response of %s: %s", url, err.Error())
	}
	return nextPage(resp.Header.Get("Link"))
}

func nextPage(link string) string {
	for _, part := range strings.Split(link, ",") {
		target, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.Contains(params, `rel="next"`) {
			next := strings.Trim(target, "<>")
			// the token goes with the request, so never leave the API host
			if !strings.HasPrefix(next, "https://api.github.com/") {
				log.Fatalf("[nextPage] Unexpected next page URL: %s", next)
			}
			return next
		}
	}
	return ""
}

func getAllPages[T any](url string, token string) []T {
	var all []T
	for url != "" {
		var page []T
		url = getJSON(url, token, &page)
		all = append(all, page...)
	}
	return all
}

func getRepositories(url string, token string) []Repository {
	repositories := getAllPages[Repository](url, token)

	// If no repositories are found, exit the program
	if len(repositories) == 0 {
		log.Fatalf("[getRepositories] No repositories found for %s", url)
	}

	// Number of repositories found for the user/organization
	fmt.Printf("[getRepositories] Number of repositories found: %d\n", len(repositories))
	return repositories
}

func getMostRecentCommit(pseudo string, repo string, token string) *Commit {
	fmt.Printf("Getting most recent commit for %s\n", repo)
	branch_url := fmt.Sprintf("https://api.github.com/repos/%s/%s/branches?per_page=100", pseudo, repo)
	fmt.Printf("Branch URL: %s\n", branch_url)
	branches := getAllPages[Branch](branch_url, token)

	var mostRecentCommit *Commit
	var mostRecentDate time.Time
	for _, branch := range branches {
		commit_url := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", pseudo, repo, branch.Name)
		fmt.Printf("Commit URL: %s\n", commit_url)
		var commit Commit
		getJSON(commit_url, token, &commit)

		commitDate, err := time.Parse(time.RFC3339, commit.Commit.Author.Date)
		if err != nil {
			log.Fatalf("[getMostRecentCommit] Error parsing commit date: %s", err.Error())
		}

		if mostRecentCommit == nil || commitDate.After(mostRecentDate) {
			mostRecentCommit = &commit
			mostRecentDate = commitDate
		}
	}

	return mostRecentCommit
}

func cloneAndPullRepo(pseudo string, repo Repository, token string, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Repository Name: %s\n", repo.Name)

	// Clone the repository
	path := fmt.Sprintf("../assets/%s/%s", pseudo, repo.Name)
	fmt.Printf("%s repository path locally: %s\n", repo.Name, path)
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		cloneCmd := gitCommand("", repo.URL, token, "clone", repo.URL, path)
		fmt.Printf("Executing \"git clone %s %s\" command\n", repo.URL, path)
		if out, err := cloneCmd.CombinedOutput(); err != nil {
			log.Fatalf("Error cloning %s: %s\n%s", repo.Name, err.Error(), string(out))
		}
	} else if err != nil {
		log.Fatalf("Error checking if %s exists: %s", path, err.Error())
	}

	// Fetch only: the previous run left a detached HEAD, which "git pull" rejects
	fmt.Printf("Executing \"git fetch --all\" command in %s\n", repo.Name)
	fetchCmd := gitCommand(path, repo.URL, token, "fetch", "--all")
	if out, err := fetchCmd.CombinedOutput(); err != nil {
		log.Fatalf("Error fetching changes for %s: %s\n%s", repo.Name, err.Error(), string(out))
	}

	// Get the most recent commit
	latest := getMostRecentCommit(pseudo, repo.Name, token)
	if latest == nil {
		fmt.Printf("%s has no branches, nothing to check out\n", repo.Name)
		Separator()
		return
	}
	mostRecentCommit := latest.SHA
	fmt.Printf("Most recent commit for %s: %s\n", repo.Name, mostRecentCommit)
	commitCmd := exec.Command("git", "checkout", mostRecentCommit)
	commitCmd.Dir = path
	if out, err := commitCmd.CombinedOutput(); err != nil {
		log.Fatalf("Error checking out commit %s for %s: %s\n%s", mostRecentCommit, repo.Name, err.Error(), string(out))
	}

	fmt.Printf("Pulled all changes for %s\n", repo.Name)
	Separator()
}
