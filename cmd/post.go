package cmd

import (
	"RaucousDave/torrent/functions"
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/spf13/cobra"
)

// postCmd sends concurrent POST requests to an HTTP endpoint.
var postCmd = &cobra.Command{
	Use:   "post",
	Short: "Send concurrent POST requests",
	Long: `Send the requested number of POST requests concurrently. When
--body-file is provided, its contents are sent as the JSON request body.
Use --output-file to persist the summary as JSON.`,
	Run: func(cmd *cobra.Command, args []string) {
		url, _ := cmd.Flags().GetString("url")
		count, _ := cmd.Flags().GetInt("count")
		bodyFile, _ := cmd.Flags().GetString("body-file")
		outputFile, _ := cmd.Flags().GetString("output-file")
		force, _ := cmd.Flags().GetBool("force")
		duration, _ := cmd.Flags().GetDuration("duration")

		resultsChan := make(chan *functions.RequestMetric, count)

		if !force {
			outputFile = functions.FileCheck(outputFile)
		}
		var body string
		if bodyFile != "" {
			bodyBytes, err := os.ReadFile(bodyFile)
			if err != nil {
				log.Fatal(err)
			}
			body = string(bodyBytes)
		}

		var wg sync.WaitGroup
		wg.Add(count)
		client := &http.Client{}
		// for i := 1; i <= count; i++ {
		// 	go func() {
		// 		defer wg.Done()
		// 		params := functions.MakeRequestParams{
		// 			URL: url, Method: "POST", Body: body,
		// 			Headers: map[string]string{"Content-Type": "application/json"},
		// 		}
		// 		metrics, err := functions.MakeRequest(client, params)
		// 		if err != nil {
		// 			resultsChan <- &functions.RequestMetric{Error: err.Error(), Url: url, Method: "POST"}
		// 			return
		// 		}
		// 		resultsChan <- metrics
		// 	}()
		// }

		ctx := context.Background()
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
							Method:  "POST",
							Headers: map[string]string{"Content-Type": "application/json"},
							Body:    body,
							URL:     url,
						}

						metrics, err := functions.MakeRequest(ctx, client, params)
						if err != nil {
							resultsChan <- &functions.RequestMetric{Error: err.Error(), Url: url, Method: "POST"}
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
	postCmd.Flags().StringP("url", "u", "", "HTTP URL to request")
	postCmd.Flags().IntP("count", "c", 1, "Number of concurrent requests")
	postCmd.Flags().StringP("body-file", "b", "", "Read the request body from this file")
	postCmd.Flags().StringP("output-file", "o", "", "Write results to this JSON file")
	postCmd.Flags().BoolP("force", "f", false, "Overwrite an existing output file without prompting")
	postCmd.Flags().DurationP("duration", "d", 30*time.Second, "How long each concurrent worker should run e.g(30s, etc.)")
	rootCmd.AddCommand(postCmd)
}
