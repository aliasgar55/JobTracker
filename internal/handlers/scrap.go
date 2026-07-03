package handlers

import (
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
)

type JobScraperHandler struct {
	jobRepo *repository.JobRepository
	scrapRepo *repository.ScrapeParamsRepository
}


type LinkedInScraper struct {
	client *http.Client
}

func NewScraper() *LinkedInScraper {
        return &LinkedInScraper{
            client: &http.Client{
                Timeout: 30 * time.Second,
            },
        }
    }

func buildParams(p *models.ScrapeParams) url.Values {

	params := url.Values{}
	params.Set("keywords", p.Keyword)
	params.Set("Location", p.Location)
	params.Set("f_SB2", string(p.Salary))

	for _, v := range p.JobType {
		params.Add("f_JT", string(v))
	}
	for _, v := range p.RemoteFilter {
		params.Add("f_WT", string(v))
	}
	for _, v := range p.ExperienceLevel {
		params.Add("f_E", string(v))
	}

	if p.DateSincePosted != "" {
		params.Set("f_TPR", string(p.DateSincePosted))
	}

    if p.Under10Applications != "" {
		params.Set("f_EA", string(p.Under10Applications))
	}

    if p.HasVerification != "" {
		params.Set("f_VJ", string(p.HasVerification))
	}

	params.Set("start", fmt.Sprintf("%d", p.Page*25))

	if p.SortBy != "" {
		params.Set("sortBy", string(p.SortBy))
	}

	return params
}

func GetRandomUserAgent() string {
 var UserAgents = []string{
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
        "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36", 
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Safari/605.1.15", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:121.0) Gecko/20100101 Firefox/121.0",
		"Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Gecko/20100101 Firefox/121.0",
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36 Edg/120.0.0.0",
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/119.0.0.0 Safari/537.36",
    }
	return UserAgents[rand.Intn(len(UserAgents))]
}

func (l *LinkedInScraper) StartScrap(w http.ResponseWriter, r *http.Request) {

}


func (l *LinkedInScraper) GetLinkedinJobList(
	params *models.ScrapeParams ,
) ([]byte, error){

	baseURL, _ := url.Parse("https://www.linkedin.com/jobs/search")
	baseURL.RawQuery = buildParams(params).Encode()

	req, err := http.NewRequest("GET", baseURL.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", GetRandomUserAgent())
	req.Header.Set("Accept", "text/html")
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Unexpected status: %d", resp.StatusCode )
	}
	return io.ReadAll(resp.Body)
}
