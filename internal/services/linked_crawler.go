package services

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/ali/linkedin-jobs/internal/models"
	"github.com/ali/linkedin-jobs/internal/repository"
)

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

func (l *LinkedInScraper) GetLinkedinJobList(
	params *models.ScrapeParams, start int, retryCount int,
) ([]byte, error) {

	baseURL, _ := url.Parse("https://www.linkedin.com/jobs-guest/jobs/api/seeMoreJobPostings/search")
	baseURL.RawQuery = buildParams(params, start).Encode()

	log.Printf("[CRAWLER] Requesting: %s", baseURL.String())

	req, err := http.NewRequest("GET", baseURL.String(), nil)
	if err != nil {
		repository.LogError("scraper", err, "Error creating request for LinkedIn job list")
		return nil, err
	}
	req.Header.Set("User-Agent", GetRandomUserAgent())
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://www.linkedin.com/jobs")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	resp, err := l.client.Do(req)
	if err != nil {
		log.Printf("[CRAWLER] ERROR: request failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("[CRAWLER] Response status: %d", resp.StatusCode)

	if resp.StatusCode == 429 {
		//  print all the headers
		if retryCount >= 5 {
			return nil, fmt.Errorf("rate limited after %d retries", retryCount)
		}
		sleepTime := 1 * (retryCount + 1)
		log.Printf("[CRAWLER] Rate limited, sleeping for %v before retrying (retry count: %d)", sleepTime, retryCount)
		time.Sleep(time.Duration(sleepTime) * time.Second)
		return l.GetLinkedinJobList(params, start, retryCount+1)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (l *LinkedInScraper) ParseJobList(htmlContent []byte, crawelerId uint) ([]models.Job, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(htmlContent))

	if err != nil {
		return nil, err
	}

	var jobs []models.Job
	doc.Find(".base-search-card").Each(func(i int, job *goquery.Selection) {
		position := job.Find(".base-search-card__title").Text()
		company := job.Find(".base-search-card__subtitle").Text()
		location := job.Find(".job-search-card__location").Text()
		dateElement := job.Find("time")
		date, _ := dateElement.Attr("datetime")
		agoText := dateElement.Text()
		salary := job.Find(".job-search-card__salary-info").Text()
		jobUrl, _ := job.Find(".base-card__full-link").Attr("href")
		companyLogo, _ := job.Find(".artdeco-entity-image").Attr("data-delayed-url")
		companyUrl, _ := job.Find(".hidden-nested-link").Attr("href")
		benefitText := job.Find(".job-posting-benefits__text").Text()
		ago, err := ParseAgoTime(agoText)
		if err != nil {
			repository.LogError("scraper", err, "Error parsing ago time")
			fmt.Printf("Error parsing ago time: %v\n", err)
		}
		jobId, err := GetJobIdFromUrl(jobUrl)
		if err != nil {
			repository.LogError("scraper", err, "Error extracting job ID from URL")
			fmt.Printf("Error extracting job ID from URL: %v\n", err)
		} else {
			jobs = append(jobs, models.Job{
				JobId:       jobId,
				Position:    strings.TrimSpace(position),
				Company:     strings.TrimSpace(company),
				Location:    strings.TrimSpace(location),
				Date:        strings.TrimSpace(date),
				Salary:      strings.TrimSpace(salary),
				JobUrl:      strings.TrimSpace(jobUrl),
				CompanyLogo: strings.TrimSpace(companyLogo),
				CompanyUrl:  strings.TrimSpace(companyUrl),
				AgoTime:     ago,
				AgoText:     strings.TrimSpace(agoText),
				BenefitText: strings.TrimSpace(benefitText),
				ScraperID:   crawelerId,
			})
		}
	})
	return jobs, nil

}

func buildParams(p *models.ScrapeParams, page int) url.Values {

	params := url.Values{}
	params.Set("keywords", p.Keyword)
	params.Set("location", p.Location)
	if p.Salary != "" {
		params.Set("f_SB2", string(p.Salary))
	}
	if p.GeoId != "" {
		params.Set("geoId", p.GeoId)
	}

	if len(p.JobType) > 0 {
		params.Add("f_JT", strings.Join(p.JobType, ","))
	}
	if len(p.RemoteFilter) > 0 {
		params.Add("f_WT", strings.Join(p.RemoteFilter, ","))
	}
	if len(p.ExperienceLevel) > 0 {
		params.Add("f_E", strings.Join(p.ExperienceLevel, ","))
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

	if page == 100 {
		params.Set("start", fmt.Sprintf("%d", 999))
	} else {
		params.Set("start", fmt.Sprintf("%d", page*10))
	}

	if p.SortBy != "" {
		params.Set("sortBy", string(p.SortBy))
	}

	return params
}

func ParseAgoTime(agoTime string) (time.Time, error) {
	now := time.Now()
	parts := strings.Fields(agoTime)
	if len(parts) < 2 {
		return now, nil
	}
	num, err := strconv.Atoi(parts[0])
	if err != nil {
		return now, nil
	}
	// lowercase
	unit := strings.ToLower(parts[1])
	switch unit {
	case "minute", "minutes":
		return now.Add(-time.Duration(num) * time.Minute), nil
	case "hour", "hours":
		return now.Add(-time.Duration(num) * time.Hour), nil
	case "day", "days":
		return now.AddDate(0, 0, -num), nil
	case "week", "weeks":
		return now.AddDate(0, 0, -7*num), nil
	case "month", "months":
		return now.AddDate(0, -num, 0), nil
	case "year", "years":
		return now.AddDate(-num, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("Unknow time unit: %s", unit)
	}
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

func GetJobIdFromUrl(JobUrl string) (string, error) {
	parsedUrl, err := url.Parse(JobUrl)
	if err != nil {
		return "999999", err
	}
	parts := strings.Split(parsedUrl.Path, "-")
	jobId := parts[len(parts)-1]
	return jobId, nil
}

func (l *LinkedInScraper) GetJobDetails(jobId string, retryCount int) ([]byte, error) {
	baseURL := fmt.Sprintf("https://www.linkedin.com/jobs-guest/jobs/api/jobPosting/%s", jobId)

	log.Printf("[CRAWLER] Requesting: %s", baseURL)

	req, err := http.NewRequest("GET", baseURL, nil)
	if err != nil {
		repository.LogError("scraper", err, "Error creating request for LinkedIn job details api")
		return nil, err
	}
	req.Header.Set("User-Agent", GetRandomUserAgent())
	req.Header.Set("Accept", "application/json, text/javascript, */*; q=0.01")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://www.linkedin.com/jobs")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")

	resp, err := l.client.Do(req)
	if err != nil {
		log.Printf("[CRAWLER] ERROR: request failed: %v", err)
		repository.LogError("scraper", err, "Error request failed LinkedIn job details api")
		return nil, err
	}

	log.Printf("[CRAWLER] Response status: %d", resp.StatusCode)

	if resp.StatusCode == 429 {
		//  print all the headers
		if retryCount >= 5 {
			return nil, fmt.Errorf("rate limited after %d retries", retryCount)
		}
		sleepTime := 1 * (retryCount + 1)
		log.Printf("[CRAWLER] Rate limited, sleeping for %v before retrying (retry count: %d)", sleepTime, retryCount)
		time.Sleep(time.Duration(sleepTime) * time.Second)
		return l.GetJobDetails(jobId, retryCount+1)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)

}

func (l *LinkedInScraper) ParseJobDetails(htmlContent []byte) (*models.JobDetail, error) {
	doc, err :=
		goquery.NewDocumentFromReader(bytes.NewReader(htmlContent))
	if err != nil {
		return nil, err
	}
	isClosed := doc.Find(".closed-job__flavor--closed").Length() > 0
	salaryRange := strings.TrimSpace(doc.Find(".compensation__salary").Text())

	// Job description HTML
	description := ""
	sel := doc.Find(".show-more-less-html__markup")
	if sel.Length() == 0 {
		sel = doc.Find(".description__text")
	}
	if sel.Length() > 0 {
		description, _ = sel.Html()
	}
	description = strings.ReplaceAll(description, "<br/><br/>", "<br/>")
    description = strings.ReplaceAll(description, "<br><br>", "<br>")


	// Applicants count
	applicants :=
		strings.TrimSpace(doc.Find(".num-applicants__caption").Text())

	// Seniority, employment type, etc from criteria list
	seniorityLevel := ""
	employmentType := ""
	jobFunction := ""
	industries := ""
	doc.Find(".description__job-criteria-item").Each(func(i int, s *goquery.Selection) {
		header := strings.TrimSpace(s.Find(".description__job-criteria-subheader").Text())
		value :=
			strings.TrimSpace(s.Find(".description__job-criteria-text").Text())
		switch header {
		case "Seniority level":
			seniorityLevel = value
		case "Employment type":
			employmentType = value
		case "Job function":
			jobFunction = value
		case "Industries":
			industries = value
		}
	})

	return &models.JobDetail{
		RawHTML:        description,
		Applicants:     applicants,
		SeniorityLevel: seniorityLevel,
		EmploymentType: employmentType,
		JobFunction:    jobFunction,
		Industries:     industries,
		IsClosed:       isClosed,
		SalaryRange:    salaryRange,
	}, nil
}
