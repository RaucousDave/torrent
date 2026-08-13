package cmd

import (
	"github.com/RaucousDave/torrent/functions"
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

// getCmd sends concurrent GET requests to an HTTP endpoint.
var getCmd = &cobra.Command{
	Use:   "get",
	Short: "Send concurrent GET requests",
	Long: `Send the requested number of GET requests concurrently and report
latency, time to first byte, response size, and status outcomes. Use
--output-file to persist the summary as JSON.`,
	Run: func(cmd *cobra.Command, args []string) {
		url, _ := cmd.Flags().GetString("url")
		count, _ := cmd.Flags().GetInt("count")
		outputFile, _ := cmd.Flags().GetString("output-file")
		force, _ := cmd.Flags().GetBool("force")
		duration, _ := cmd.Flags().GetDuration("duration")
		resultsChan := make(chan *functions.RequestMetric, count)

		if !force {
			outputFile = functions.FileCheck(outputFile)
		}
		var wg sync.WaitGroup
		wg.Add(count)

		ctx := context.Background()
		client := &http.Client{}
		// for i := 1; i <= count; i++ {
		// 	go func() {
		// 		defer wg.Done()
		// 		params := functions.MakeRequestParams{
		// 			URL:     url,
		// 			Method:  "GET",
		// 			Body:    "",
		// 			Headers: map[string]string{},
		// 		}

		// 		deadline := time.Now().Add(duration)
		// 		if time.Now().After(deadline) {
		// 			break
		// 		}

		// 		metrics, err := functions.MakeRequest(ctx, client, params)
		// 		if err != nil {
		// 			resultsChan <- &functions.RequestMetric{Error: err.Error(), Url: url, Method: "GET"}
		// 			return
		// 		}
		// 		resultsChan <- metrics
		// 	}()
		// }

		for i := 1; i <= count; i++ {
			go func() {
				defer wg.Done()

				workerCtx, cancel := context.WithTimeout(ctx, duration)
				defer cancel()

				for {
					select {
					case <-workerCtx.Done():
						return
					default:
						params := functions.MakeRequestParams{
							URL:     url,
							Method:  "GET",
							Body:    "",
							Headers: map[string]string{},
						}

						metrics, err := functions.MakeRequest(ctx, client, params)
						if err != nil {
							resultsChan <- &functions.RequestMetric{Error: err.Error(), Url: url, Method: "GET"}
							continue
						}
						resultsChan <- metrics

					}
				}
			}()
		}
		go func() {
			wg.Wait()
			close(resultsChan)
		}()

		var metrics []*functions.RequestMetric
		for metric := range resultsChan {
			metrics = append(metrics, metric)
		}

		functions.ProcessAndExportResults(count, metrics, outputFile)
	},
}

func init() {
	getCmd.Flags().StringP("url", "u", "", "HTTP URL to request")
	getCmd.Flags().IntP("count", "c", 1, "Number of concurrent requests")
	getCmd.Flags().StringP("output-file", "o", "", "Write results to this JSON file")
	getCmd.Flags().BoolP("force", "f", false, "Overwrite an existing output file without prompting")
	getCmd.Flags().DurationP("duration", "d", 30*time.Second, "How long each concurrent worker should run (e.g 	30s, etc.)")
	rootCmd.AddCommand(getCmd)
}
