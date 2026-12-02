package syncmongo

import "sync"

type HTMLParser interface {
	GetURLs(url string) []string
}

type Crawler struct {
	lookup map[string]bool // Tracks URLs already discovered
	mu     sync.Mutex      // Protects lookup and result
	result []string        // All unique URLs visited
}

func NewCrawler() *Crawler {
	return &Crawler{
		lookup: make(map[string]bool),
		result: []string{},
	}
}

func (c *Crawler) Crawl(
	startURL string,
	parser HTMLParser,
	workers int,
) []string {
	if workers < 1 {
		workers = 1
	}
	c.mu.Lock()
	c.lookup = make(map[string]bool)
	c.result = []string{}
	c.lookup[startURL] = true
	c.result = append(c.result, startURL)
	c.mu.Unlock()
	queue := make(chan string, 1024)

	var wg sync.WaitGroup
	wg.Add(1)
	queue <- startURL
	var workerWg sync.WaitGroup
	workerWg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer workerWg.Done()

			for url := range queue {
				urls := parser.GetURLs(url)

				for _, nextURL := range urls {
					c.mu.Lock()

					if !c.lookup[nextURL] {
						c.lookup[nextURL] = true
						c.result = append(c.result, nextURL)
						wg.Add(1)
						queue <- nextURL
					}

					c.mu.Unlock()
				}

				wg.Done()
			}
		}()
	}
	wg.Wait()

	close(queue)
	workerWg.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	result := make([]string, len(c.result))
	copy(result, c.result)
	return result
}
