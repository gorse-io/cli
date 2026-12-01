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
	"encoding/json"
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
	RunE: func(cmd *cobra.Command, args []string) error {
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
		return writeln(cmd.OutOrStdout(), t.Render())
	},
}

var DumpCmd = &cobra.Command{
	Use:   "dump <file>",
	Short: "Dump all Gorse data as a binary backup",
	Example: `  # Dump data to a backup file
  gorse-cli dump backup.bin`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		outputPath := args[0]
		file, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("failed to create dump file %q: %w", outputPath, err)
		}
		err = newClient(cmd).Dump(file)
		closeErr := file.Close()
		if err != nil {
			return fmt.Errorf("admin API request failed: %w", err)
		}
		if closeErr != nil {
			return fmt.Errorf("failed to close dump file: %w", closeErr)
		}
		return writeln(cmd.OutOrStdout(), "Data dumped to "+outputPath)
	},
}

var RestoreCmd = &cobra.Command{
	Use:   "restore <file>",
	Short: "Restore Gorse data from a binary backup",
	Example: `  # Restore data from a backup file
 gorse-cli restore backup.bin`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := writef(cmd.OutOrStdout(), "Restore data from %s? Existing users, items, feedback, and cache will be overwritten. Confirm [y/N]: ", args[0]); err != nil {
			return err
		}
		input, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fmt.Errorf("failed to read confirmation: %w", err)
		}
		if !strings.EqualFold(strings.TrimSpace(input), "y") {
			return writeln(cmd.OutOrStdout(), "Restore canceled")
		}
		file, err := os.Open(args[0])
		if err != nil {
			return fmt.Errorf("failed to open restore file %q: %w", args[0], err)
		}
		stats, err := newClient(cmd).Restore(struct{ io.Reader }{file})
		closeErr := file.Close()
		if err != nil {
			return fmt.Errorf("admin API request failed: %w", err)
		}
		if closeErr != nil {
			return fmt.Errorf("failed to close restore file: %w", closeErr)
		}
		return writef(cmd.OutOrStdout(), "Restored %d users, %d items, %d feedback in %s.\n",
			stats.Users, stats.Items, stats.Feedback, stats.Duration)
	},
}

var GetStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Get global statistics",
	RunE: func(cmd *cobra.Command, args []string) error {
		stats, err := newClient(cmd).GetStats()
		if err != nil {
			cmd.PrintErrf("Error: admin API request failed: %v\n", err)
			os.Exit(1)
		}
		output := cmd.OutOrStdout()
		return writef(output, "BinaryVersion:          %s\n"+
			"LatestItemsUpdateTime:  %s\n"+
			"MatchingModelFitTime:   %s\n"+
			"MatchingModelScore:\n%s\n"+
			"NumItemLabels:          %d\n"+
			"NumItems:               %d\n"+
			"NumServers:             %d\n"+
			"NumTotalPosFeedback:    %d\n"+
			"NumUserLabels:          %d\n"+
			"NumUsers:               %d\n"+
			"NumValidNegFeedback:    %d\n"+
			"NumValidPosFeedback:    %d\n"+
			"NumWorkers:             %d\n"+
			"PopularItemsUpdateTime: %s\n"+
			"RankingModelFitTime:    %s\n"+
			"RankingModelScore:\n%s\n",
			stats.BinaryVersion,
			formatTimestamp(stats.LatestItemsUpdateTime),
			formatTimestamp(stats.MatchingModelFitTime),
			lo.Must(json.MarshalIndent(stats.MatchingModelScore, "", "\t")),
			stats.NumItemLabels,
			stats.NumItems,
			stats.NumServers,
			stats.NumTotalPosFeedback,
			stats.NumUserLabels,
			stats.NumUsers,
			stats.NumValidNegFeedback,
			stats.NumValidPosFeedback,
			stats.NumWorkers,
			formatTimestamp(stats.PopularItemsUpdateTime),
			formatTimestamp(stats.RankingModelFitTime),
			lo.Must(json.MarshalIndent(stats.RankingModelScore, "", "\t")))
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
