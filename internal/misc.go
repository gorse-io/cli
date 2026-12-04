// Copyright 2026 gorse Project Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package internal

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gorse-io/gorse/client"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

var PsCmd = &cobra.Command{
	Use:   "ps",
	Short: "List task progress",
	Run: func(cmd *cobra.Command, args []string) {
		tasks, err := newClient(cmd).GetTasks()
		if err != nil {
			cmd.PrintErrf("Error: admin API request failed: %v\n", err)
			os.Exit(1)
		}
		t := table.NewWriter()
		t.SetStyle(table.Style{Box: table.BoxStyle{PaddingRight: "  "}})
		t.SuppressTrailingSpaces()
		t.AppendHeader(table.Row{"NAME", "STATUS", "PROGRESS", "START-TIME", "FINISH-TIME"})
		for _, task := range tasks {
			progress := task.Error
			if progress == "" {
				progress = formatProgressBar(task.Count, task.Total)
			}
			t.AppendRow(table.Row{task.Name, task.Status, progress, formatTimestamp(task.StartTime), formatTimestamp(task.FinishTime)})
		}
		lo.Must(fmt.Fprintln(cmd.OutOrStdout(), t.Render()))
	},
}

var DumpCmd = &cobra.Command{
	Use:   "dump <file>",
	Short: "Dump all Gorse data as a binary backup",
	Example: `  # Dump data to a backup file
  gorse-cli dump backup.bin`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		outputPath := args[0]
		file, err := os.Create(outputPath)
		if err != nil {
			cmd.PrintErrf("Error: failed to create dump file %q: %v\n", outputPath, err)
			os.Exit(1)
		}
		err = newClient(cmd).Dump(file)
		closeErr := file.Close()
		if err != nil {
			cmd.PrintErrf("Error: admin API request failed: %v\n", err)
			os.Exit(1)
		}
		if closeErr != nil {
			cmd.PrintErrf("Error: failed to close dump file: %v\n", closeErr)
			os.Exit(1)
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Data dumped to "+outputPath)
	},
}

var RestoreCmd = &cobra.Command{
	Use:   "restore <file>",
	Short: "Restore Gorse data from a binary backup",
	Example: `  # Restore data from a backup file
 gorse-cli restore backup.bin`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(cmd.OutOrStdout(), "Restore data from %s? Existing users, items, feedback, and cache will be overwritten. Confirm [y/N]: ", args[0])
		input, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			cmd.PrintErrf("Error: failed to read confirmation: %v\n", err)
			os.Exit(1)
		}
		if !strings.EqualFold(strings.TrimSpace(input), "y") {
			fmt.Fprintln(cmd.OutOrStdout(), "Restore canceled")
			return
		}
		file, err := os.Open(args[0])
		if err != nil {
			cmd.PrintErrf("Error: failed to open restore file %q: %v\n", args[0], err)
			os.Exit(1)
		}
		stats, err := newClient(cmd).Restore(io.NopCloser(file))
		closeErr := file.Close()
		if err != nil {
			cmd.PrintErrf("Error: admin API request failed: %v\n", err)
			os.Exit(1)
		}
		if closeErr != nil {
			cmd.PrintErrf("Error: failed to close restore file: %v\n", closeErr)
			os.Exit(1)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Restored %d users, %d items, %d feedback in %s.\n",
			stats.Users, stats.Items, stats.Feedback, stats.Duration)
	},
}

var GetStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Get global statistics",
	Run: func(cmd *cobra.Command, args []string) {
		stats, err := newClient(cmd).GetStats()
		if err != nil {
			cmd.PrintErrf("Error: admin API request failed: %v\n", err)
			os.Exit(1)
		}
		output := cmd.OutOrStdout()
		_, _ = fmt.Fprintf(output, "BinaryVersion:          %s\n", stats.BinaryVersion)
		_, _ = fmt.Fprintf(output, "LatestItemsUpdateTime:  %s\n", formatTimestamp(stats.LatestItemsUpdateTime))
		_, _ = fmt.Fprintf(output, "MatchingModelFitTime:   %s\n", formatTimestamp(stats.MatchingModelFitTime))
		_, _ = fmt.Fprintf(output, "MatchingModelScore:\n%s\n", lo.Must(json.Marshal(stats.MatchingModelScore, jsontext.WithIndent("\t"), json.Deterministic(true))))
		_, _ = fmt.Fprintf(output, "NumItemLabels:          %d\n", stats.NumItemLabels)
		_, _ = fmt.Fprintf(output, "NumItems:               %d\n", stats.NumItems)
		_, _ = fmt.Fprintf(output, "NumServers:             %d\n", stats.NumServers)
		_, _ = fmt.Fprintf(output, "NumTotalPosFeedback:    %d\n", stats.NumTotalPosFeedback)
		_, _ = fmt.Fprintf(output, "NumUserLabels:          %d\n", stats.NumUserLabels)
		_, _ = fmt.Fprintf(output, "NumUsers:               %d\n", stats.NumUsers)
		_, _ = fmt.Fprintf(output, "NumValidNegFeedback:    %d\n", stats.NumValidNegFeedback)
		_, _ = fmt.Fprintf(output, "NumValidPosFeedback:    %d\n", stats.NumValidPosFeedback)
		_, _ = fmt.Fprintf(output, "NumWorkers:             %d\n", stats.NumWorkers)
		_, _ = fmt.Fprintf(output, "PopularItemsUpdateTime: %s\n", formatTimestamp(stats.PopularItemsUpdateTime))
		_, _ = fmt.Fprintf(output, "RankingModelFitTime:    %s\n", formatTimestamp(stats.RankingModelFitTime))
		_, _ = fmt.Fprintf(output, "RankingModelScore:\n%s\n", lo.Must(json.Marshal(stats.RankingModelScore, jsontext.WithIndent("\t"), json.Deterministic(true))))
	},
}

func requireEndpointAndKey(cmd *cobra.Command) (string, string) {
	endpoint, apiKey := getEndpointAndKey(cmd)
	if endpoint == "" || apiKey == "" {
		switch {
		case endpoint == "" && apiKey == "":
			cmd.PrintErrln("Error: no Gorse application is selected and no endpoint/API key was provided.")
			cmd.PrintErrln()
			cmd.PrintErrln("Create an application:")
			cmd.PrintErrln("  gorse-cli application add dev --endpoint http://localhost:8088")
			cmd.PrintErrln("Or use environment variables:")
			cmd.PrintErrln("  GORSE_ADMIN_ENDPOINT=http://localhost:8088 GORSE_ADMIN_API_KEY=<api-key> " + cmd.CommandPath())
			cmd.PrintErrln("Or pass credentials for this command:")
			cmd.PrintErrln("  " + cmd.CommandPath() + " --endpoint http://localhost:8088 --api-key <api-key>")
			os.Exit(1)
		case endpoint == "":
			cmd.PrintErrln("Error: missing Gorse base URL.")
			cmd.PrintErrln()
			cmd.PrintErrln("Use a saved application:")
			cmd.PrintErrln("  gorse-cli application use <name>")
			cmd.PrintErrln("Or set an environment variable:")
			cmd.PrintErrln("  GORSE_ADMIN_ENDPOINT=http://localhost:8088 " + cmd.CommandPath())
			cmd.PrintErrln("Or pass an endpoint:")
			cmd.PrintErrln("  " + cmd.CommandPath() + " --endpoint http://localhost:8088")
			os.Exit(1)
		case apiKey == "":
			cmd.PrintErrln("Error: missing Gorse admin API key.")
			cmd.PrintErrln()
			cmd.PrintErrln("Save it in an application:")
			cmd.PrintErrln("  gorse-cli application add <name> --endpoint http://localhost:8088")
			cmd.PrintErrln("Or set an environment variable:")
			cmd.PrintErrln("  GORSE_ADMIN_API_KEY=<api-key> " + cmd.CommandPath())
			cmd.PrintErrln("Or pass it for this command:")
			cmd.PrintErrln("  " + cmd.CommandPath() + " --api-key <api-key>")
			os.Exit(1)
		}
	}
	return endpoint, apiKey
}

func newClient(cmd *cobra.Command) *client.AdminClient {
	endpoint, apiKey := requireEndpointAndKey(cmd)
	return client.NewAdminClient(endpoint, apiKey)
}
