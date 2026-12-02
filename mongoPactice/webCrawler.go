package mongopactice

import "sync"

type HTMLParser interface {
	GetURLs(url string) []string
}

type Crawler struct {
	lookup map[string]bool
	mu     sync.Mutex
	result []string
}

func NewCrawler() Crawler {
	return Crawler{
		lookup: make(map[string]bool),
		result: []string{},
	}
}

func (c *Crawler) Crawl(
	startURL string,
	parser HTMLParser,
	workers int,
) []string {
	urls := parser.GetURLs(startURL)
	if len(urls) < 1 {
		return c.result
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go c.dfs(urls, parser, &wg)
	wg.Wait()
	return c.result
}

func (c *Crawler) dfs(urls []string, parser HTMLParser, wg *sync.WaitGroup) {
	if len(urls) < 1 {
		return
	}
	for i := 0; i < len(urls); i++ {
		defer wg.Done()
		c.mu.Lock()
		defer c.mu.Unlock()

		if c.lookup[urls[i]] {
			continue
		}
		newUrls := parser.GetURLs(urls[i])
		c.lookup[urls[i]] = true
		c.result = append(c.result, urls[i])

		wg.Add(1)
		go c.dfs(newUrls, parser, wg)
	}
}

/*
Other MongoDB interview questions worth practicing









1. Finite Concurrent Web Crawler
Highest priority
Reported August 2026
Crawl every URL reachable from a starting URL exactly once. Start with a single-threaded implementation, then add concurrency, deduplication, safe termination, and failure handling.

Reddit
+1















2. Lazy Union Iterator
Reported August 2026
Merge two sorted integer iterators lazily, preserve duplicates, and resolve ties by choosing the left iterator first.

PracHub















3. Trie / Prefix Tree
Implement insertion, word lookup, and prefix search. Explore memory efficiency and concurrent access if asked. Trie implementation appears in recent MongoDB SWE question collections.

LeakCode















4. Recursive Key Search in Nested JSON
Reported August 2026
Search nested objects and arrays for a key. Clarify duplicate matches, traversal behavior, and missing keys.

PracHub















5. Billing and Invoice Generator
Design invoices with line items, tax calculation, totals, and invoice lifecycle management. This introduces domain modeling and business rules rather than concurrent collections.

LeakCode















6. Dependency Resolver
Resolve package dependencies in a valid execution order, detect cycles, and handle missing dependencies. This is a useful additional exercise, though I haven't verified it as a recent MongoDB-specific LLD report.



What I recommend for you
You've already practiced connection pools, expiring queues, rate limiters, blocking queues, snapshot stores, and LRU caches.
Do the Finite Concurrent Web Crawler next. It is a meaningful change of problem type and a recent interview report explicitly describes it. It's more accurately a concurrency-focused coding exercise than a classic LLD, but that makes it particularly relevant to MongoDB's reported interview style.
If you want to stay strictly with classic LLD, choose the Billing and Invoice Generator instead.

Question	Reported evidence
Key-value store with snapshots	Senior SWE interview report dated September 12, 2026.

Glassdoor
Rate limiter and LLD-style coding	Interview report dated September 4, 2026.

Glassdoor
Lazy Union Iterator	MongoDB interview listing dated August 25–26, 2026.

1Point3Acres
+1
Recursive key search in nested JSON	MongoDB interview-preparation listing dated August 18, 2026.

PracHub
Concurrent web crawler	MongoDB interview-preparation listings dated August 9–14, 2026.

PracHub
*/
