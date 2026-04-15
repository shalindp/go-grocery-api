package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/deepteams/webp"
	"github.com/rs/zerolog"
)

type ISupermarketClient interface {
	GetCategories() *[]*common.Category
	GetProductPrice(storeId string, storeSKu string) *common.Price
	GetProducts() *[]*common.StoreProduct

	SearchProducts(term string, storeId string) *[]*common.StoreProduct
}

type SupermarketClientSettings struct {
	Name           string
	DelayBetweenMs int
	BatchSize      int
	baseUrl        string
	headers        map[string]string
	cookies        []*http.Cookie
}

type SupermarketRequest struct {
	Request   *http.Request
	ParseType interface{}
	Result    chan SupermarketResult
}

type SupermarketResult struct {
	HttpResponse *http.Response
	Value        interface{}
}

type SupermarketClient struct {
	httpClient  *http.Client
	logger      *zerolog.Logger
	settings    SupermarketClientSettings
	jobQueue    chan *SupermarketRequest
	debugEnable bool
}

func (receiver *SupermarketClient) processJobs() {
	if receiver.settings.BatchSize <= 0 {
		receiver.settings.BatchSize = 1
	}

	go func() {
		timeoutEnabled := receiver.settings.DelayBetweenMs > 0
		var batchTimer *time.Timer
		batchCounter := 0

		for {
			batchCounter++
			batch := make([]*SupermarketRequest, 0, receiver.settings.BatchSize)

			collecting := true

			if timeoutEnabled {
				batchTimer = time.NewTimer(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)
				defer batchTimer.Stop()
			}

			for collecting {
				if timeoutEnabled {
					select {
					case job, ok := <-receiver.jobQueue:
						if !ok {
							return
						}
						batch = append(batch, job)

						if !batchTimer.Stop() {
							select {
							case <-batchTimer.C:
							default:
							}
						}
						batchTimer.Reset(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)

						if len(batch) >= receiver.settings.BatchSize {
							collecting = false
						}
					case <-batchTimer.C:
						collecting = false
					}
				} else {
					job, ok := <-receiver.jobQueue
					if !ok {
						return
					}
					batch = append(batch, job)

					if len(batch) >= receiver.settings.BatchSize {
						collecting = false
					}
				}
			}

			if len(batch) == 0 {
				continue
			}

			var wg sync.WaitGroup
			for idx, job := range batch {
				wg.Add(1)
				go func(j *SupermarketRequest, jobIndex int) {
					defer wg.Done()

					resp, err := receiver.httpClient.Do(j.Request)
					t := SupermarketResult{
						HttpResponse: resp,
					}

					if err != nil {
						receiver.logger.Error().Err(err).Str("path", j.Request.URL.Path).Msg("failed to execute HTTP request")
						return
					}
					defer resp.Body.Close()

					body, err := io.ReadAll(resp.Body)
					if err != nil {
						receiver.logger.Error().Err(err).Str("path", j.Request.URL.Path).Msg("failed to read response body")
						return
					}

					if resp.StatusCode != http.StatusOK {
						receiver.logger.Error().Int("status", resp.StatusCode).Str("path", j.Request.URL.Host+j.Request.URL.Path+j.Request.URL.RawQuery).Str("body", string(body)).Msg("received non-success status code")
					}

					if j.ParseType != nil {
						if err := json.Unmarshal(body, j.ParseType); err != nil {
							receiver.logger.Error().Err(err).Msg("failed to unmarshal response")
						}

					}

					t.Value = j.ParseType
					j.Result <- t
				}(job, idx)
			}
			wg.Wait()
		}
	}()
}

func (receiver *SupermarketClient) QueueJob(supermarketRequest *SupermarketRequest) {
	receiver.jobQueue <- supermarketRequest
}

func (receiver *SupermarketClient) AddHeaders(req *http.Request) {
	for key, value := range receiver.settings.headers {
		req.Header.Set(key, value)
	}

}

func (receiver *SupermarketClient) DownloadProductImages(allProducts []*common.StoreProduct, staticPath string, quality float32) {
	if quality <= 0 {
		quality = 80
	}
	if quality > 100 {
		quality = 100
	}

	const maxConcurrent = 50
	semaphore := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	completed := 0
	var mu sync.Mutex

	hashToFiles := make(map[string][]string)

	for i, product := range allProducts {
		wg.Add(1)
		go func(i int, product *common.StoreProduct) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			filename := filepath.Join(staticPath, product.Barcode+".webp")

			if _, err := os.Stat(filename); err == nil {
				return
			}

			resp, err := receiver.httpClient.Get(product.ImgUrl)
			if err != nil {
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Str("url", product.ImgUrl).Msg("failed to download image")
				return
			}
			defer resp.Body.Close()

			img, _, err := image.Decode(resp.Body)
			if err != nil {
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Str("url", product.ImgUrl).Msg("failed to decode image")
				return
			}

			f, err := os.Create(filename)
			if err != nil {
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Msg("failed to create file")
				return
			}

			if err := webp.Encode(f, img, &webp.EncoderOptions{Quality: quality}); err != nil {
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Msg("failed to encode webp")
				f.Close()
				return
			}
			f.Close()

			hash := computeFileHash(filename)
			mu.Lock()
			hashToFiles[hash] = append(hashToFiles[hash], filename)
			completed++
			percentage := float32(completed) / float32(len(allProducts)) * 100
			mu.Unlock()

			if completed%500 == 0 || completed == len(allProducts) {
				receiver.logger.Info().Int("completed", completed).Int("total", len(allProducts)).Float32("percentage", percentage).Msg("image download progress")
			}
		}(i, product)
	}

	wg.Wait()

	receiver.cleanupDuplicateImages(hashToFiles)

	receiver.logger.Info().Str("Store Name", receiver.settings.Name).Msg("successfully downloaded and converted all images")
}

func computeFileHash(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

func (receiver *SupermarketClient) cleanupDuplicateImages(hashToFiles map[string][]string) {
	const duplicateThreshold = 5

	deletedCount := 0
	for _, files := range hashToFiles {
		if len(files) >= duplicateThreshold {
			for _, f := range files {
				if err := os.Remove(f); err == nil {
					deletedCount++
				}
			}
		}
	}

	if deletedCount > 0 {
		receiver.logger.Info().Int("count", deletedCount).Msg("deleted duplicate placeholder images")
	}
}
