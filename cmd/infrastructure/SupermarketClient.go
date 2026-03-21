package infrastructure

import (
	"GroceryGoApi/cmd/infrastructure/models/common"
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
}

type SupermarketClientSettings struct {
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
			currentBatchNum := batchCounter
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
						queueDepth := len(receiver.jobQueue)
						batch = append(batch, job)

						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("queueDepth", queueDepth).
								Int("batchesAhead", queueDepth/receiver.settings.BatchSize).
								Int("batchNumber", currentBatchNum).
								Int("jobInBatch", len(batch)).
								Str("path", job.Request.URL.Path).
								Msg("job received")
						}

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
					queueDepth := len(receiver.jobQueue)
					batch = append(batch, job)

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("queueDepth", queueDepth).
							Int("batchesAhead", queueDepth/receiver.settings.BatchSize).
							Int("batchNumber", currentBatchNum).
							Int("jobInBatch", len(batch)).
							Str("path", job.Request.URL.Path).
							Msg("job received")
					}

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

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("batchNumber", currentBatchNum).
							Int("jobInBatch", jobIndex+1).
							Str("path", j.Request.URL.Path).
							Int("status", resp.StatusCode).
							Int("bodyLen", len(body)).
							Msg("response received")
					}

					if resp.StatusCode != http.StatusOK {
						receiver.logger.Error().Int("status", resp.StatusCode).Str("path", j.Request.URL.RawPath).Msg("received non-success status code")
						return
					}

					if j.ParseType != nil {
						if err := json.Unmarshal(body, j.ParseType); err != nil {
							receiver.logger.Error().Err(err).Msg("failed to unmarshal response")
							return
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
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Msg("failed to download image")
				return
			}
			defer resp.Body.Close()

			img, _, err := image.Decode(resp.Body)
			if err != nil {
				receiver.logger.Error().Err(err).Str("barcode", product.Barcode).Msg("failed to decode image")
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

			mu.Lock()
			completed++
			percentage := float32(completed) / float32(len(allProducts)) * 100
			mu.Unlock()

			if completed%500 == 0 || completed == len(allProducts) {
				receiver.logger.Info().Int("completed", completed).Int("total", len(allProducts)).Float32("percentage", percentage).Msg("image download progress")
			}
		}(i, product)
	}

	wg.Wait()
	receiver.logger.Info().Msg("successfully downloaded and converted all images")
}
