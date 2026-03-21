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
	jobQueue    chan SupermarketRequest
	debugEnable bool
}

func (receiver *SupermarketClient) processJobs() {
	if receiver.settings.BatchSize <= 0 {
		receiver.settings.BatchSize = 1
	}

	if receiver.debugEnable {
		receiver.logger.Debug().Int("batchSize", receiver.settings.BatchSize).Int("delayBetweenMs", receiver.settings.DelayBetweenMs).Msg("processJobs: started")
	}

	go func() {
		timeoutEnabled := receiver.settings.DelayBetweenMs > 0
		var batchTimer *time.Timer
		jobCounter := 0

		if receiver.debugEnable {
			receiver.logger.Debug().Bool("timeoutEnabled", timeoutEnabled).Msg("processJobs: timeoutEnabled setup")
		}

		for {
			batch := make([]SupermarketRequest, 0, receiver.settings.BatchSize)
			batchStartTime := time.Now()

			collecting := true

			if timeoutEnabled {
				batchTimer = time.NewTimer(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)
				defer batchTimer.Stop()

				if receiver.debugEnable {
					receiver.logger.Debug().Int("delayMs", receiver.settings.DelayBetweenMs).Msg("processJobs: timeout timer created")
				}
			}

			for collecting {
				if timeoutEnabled {
					select {
					case job, ok := <-receiver.jobQueue:
						if !ok {
							if receiver.debugEnable {
								receiver.logger.Debug().Msg("processJobs: jobQueue closed, exiting goroutine")
							}
							return
						}
						jobCounter++
						batch = append(batch, job)

						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("totalJobsReceived", jobCounter).
								Int("currentBatchSize", len(batch)).
								Str("jobPath", job.Request.URL.Path).
								Str("jobQuery", job.Request.URL.RawQuery).
								Bool("hasParseType", job.ParseType != nil).
								Bool("hasResultChan", job.Result != nil).
								Msg("processJobs: job received from queue")
						}

						if !batchTimer.Stop() {
							<-batchTimer.C
						}
						batchTimer.Reset(time.Duration(receiver.settings.DelayBetweenMs) * time.Millisecond)

						if len(batch) >= receiver.settings.BatchSize {
							collecting = false
							if receiver.debugEnable {
								receiver.logger.Debug().Int("batchSize", len(batch)).Msg("processJobs: batch full, stopping collection")
							}
						}
					case <-batchTimer.C:
						collecting = false
						if receiver.debugEnable {
							receiver.logger.Debug().Msg("processJobs: timeout triggered, stopping collection")
						}
					}
				} else {
					job, ok := <-receiver.jobQueue
					if !ok {
						if receiver.debugEnable {
							receiver.logger.Debug().Int("totalJobsProcessed", jobCounter).Msg("processJobs: jobQueue closed, exiting goroutine")
						}
						return
					}
					jobCounter++
					batch = append(batch, job)

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("totalJobsReceived", jobCounter).
							Int("currentBatchSize", len(batch)).
							Str("jobPath", job.Request.URL.Path).
							Str("jobQuery", job.Request.URL.RawQuery).
							Bool("hasParseType", job.ParseType != nil).
							Bool("hasResultChan", job.Result != nil).
							Msg("processJobs: job received from queue (no timeout)")
					}

					if len(batch) >= receiver.settings.BatchSize {
						collecting = false
						if receiver.debugEnable {
							receiver.logger.Debug().Int("batchSize", len(batch)).Msg("processJobs: batch full, stopping collection")
						}
					}
				}
			}

			if len(batch) == 0 {
				if receiver.debugEnable {
					receiver.logger.Debug().Msg("processJobs: empty batch, continuing to next iteration")
				}
				continue
			}

			if receiver.debugEnable {
				receiver.logger.Debug().
					Int("batchSize", len(batch)).
					Int64("collectionDurationMs", time.Since(batchStartTime).Milliseconds()).
					Msg("processJobs: executing batch")
			}

			var wg sync.WaitGroup
			for idx, job := range batch {
				wg.Add(1)
				go func(j SupermarketRequest, jobIndex int) {
					defer wg.Done()

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("jobIndex", jobIndex).
							Int("totalJobsInBatch", len(batch)).
							Str("requestMethod", j.Request.Method).
							Str("requestURL", j.Request.URL.String()).
							Str("requestPath", j.Request.URL.Path).
							Str("requestQuery", j.Request.URL.RawQuery).
							Msg("processJobs: starting HTTP request")
					}

					resp, err := receiver.httpClient.Do(j.Request)
					if err != nil {
						receiver.logger.Error().Err(err).Str("path", j.Request.URL.Path).Msg("failed to execute HTTP request")
						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Err(err).
								Msg("processJobs: HTTP request failed")
						}
						return
					}

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("jobIndex", jobIndex).
							Int("statusCode", resp.StatusCode).
							Str("statusText", resp.Status).
							Msg("processJobs: HTTP response received")
					}

					defer resp.Body.Close()
					body, err := io.ReadAll(resp.Body)
					if err != nil {
						receiver.logger.Error().Err(err).Str("path", j.Request.URL.Path).Msg("failed to read response body")
						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Err(err).
								Msg("processJobs: failed to read response body")
						}
						return
					}

					if receiver.debugEnable {
						receiver.logger.Debug().
							Int("jobIndex", jobIndex).
							Int("bodyLength", len(body)).
							Str("bodyPreview", string(body)).
							Str("path", j.Request.URL.Path).
							Msg("processJobs: raw response body")
					}

					if resp.StatusCode != http.StatusOK {
						receiver.logger.Error().Int("status", resp.StatusCode).Str("path", j.Request.URL.RawPath).Msg("received non-success status code")
						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Int("statusCode", resp.StatusCode).
								Str("body", string(body)).
								Msg("processJobs: non-OK status received, skipping parse")
						}
						return
					}

					if j.ParseType != nil {
						if err := json.Unmarshal(body, j.ParseType); err != nil {
							receiver.logger.Error().Err(err).Msg("failed to unmarshal response")
							if receiver.debugEnable {
								receiver.logger.Debug().
									Int("jobIndex", jobIndex).
									Err(err).
									Str("body", string(body)).
									Msg("processJobs: JSON unmarshal failed")
							}
							return
						}

						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Msg("processJobs: JSON unmarshal successful")
						}

						t := SupermarketResult{
							HttpResponse: resp,
							Value:        j.ParseType,
						}

						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Str("path", j.Request.URL.Path).
								Bool("resultChanNil", j.Result == nil).
								Bool("resultChanOpen", true).
								Msg("processJobs: sending result to channel")
						}

						j.Result <- t

						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Str("path", j.Request.URL.Path).
								Msg("processJobs: result sent to channel")
						}
					} else {
						if receiver.debugEnable {
							receiver.logger.Debug().
								Int("jobIndex", jobIndex).
								Str("path", j.Request.URL.Path).
								Msg("processJobs: no ParseType, skipping result send")
						}
					}
				}(job, idx)
			}
			wg.Wait()

			if receiver.debugEnable {
				receiver.logger.Debug().
					Int("batchSize", len(batch)).
					Int64("batchDurationMs", time.Since(batchStartTime).Milliseconds()).
					Int("totalJobsProcessed", jobCounter).
					Msg("processJobs: batch completed")
			}
		}
	}()
}

func (receiver *SupermarketClient) QueueJob(supermarketRequest SupermarketRequest) {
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
