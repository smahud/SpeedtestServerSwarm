// Command attempttimeline is the CLI front for internal/attempttimeline
// (V35 §2): read a sanitized attempt bundle, print the ordered
// per-attempt event sequence with phases, endpoint-decision chain,
// two-sided matches and explicit unknowns. Exit codes: 0 assembled
// (with integrity notes counted, never hidden), 3 usage/IO error.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/smahud/SpeedtestServerSwarm/internal/attempttimeline"
)

const usage = `attempttimeline - V35 §2 sanitized per-attempt log reader

usage:
  attempttimeline -bundle attempt-bundle.json [-json out.json]

The bundle lists sanitized records from any number of evidence sources
(server metrics, client logs, passive observations) with source id +
record position, timestamp + clock uncertainty, side (client/server),
connection label, event name, activity classification and byte counts.
The tool assembles the mandated ordered chain

  candidates -> selection -> first_contact -> additional connections
  -> download/upload phase -> finalization

distinguishes endpoints already known before the first contact from
addresses first used after a server response (time order alone never
proves referral), merges two-sided observations, keeps unknowns
explicitly null, and reports client/server byte mismatches without
reconciling them. Synthetic bundles are banner-marked SYNTHETIC.

exit codes: 0 assembled | 3 usage/IO
`

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("attempttimeline", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bundle := fs.String("bundle", "", "attempt bundle JSON file")
	jsonPath := fs.String("json", "", "write the full structured timeline JSON to this path")
	if err := fs.Parse(args); err != nil {
		fmt.Fprint(stderr, usage)
		return 3
	}
	if *bundle == "" {
		fmt.Fprint(stderr, usage)
		return 3
	}
	b, err := attempttimeline.LoadBundle(*bundle)
	if err != nil {
		fmt.Fprintf(stderr, "load %s: %v\n", *bundle, err)
		return 3
	}
	r := attempttimeline.Assemble(b)
	if *jsonPath != "" {
		out, err := json.MarshalIndent(r, "", "  ")
		if err == nil {
			err = os.WriteFile(*jsonPath, out, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "write %s: %v\n", *jsonPath, err)
			return 3
		}
	}
	fmt.Fprintln(stdout, attempttimeline.Summary(r))
	for _, m := range r.Integrity {
		fmt.Fprintf(stdout, "  ! %s\n", m)
	}
	for _, u := range r.Unknowns {
		fmt.Fprintf(stdout, "  ? %s\n", u)
	}
	for _, a := range r.EndpointChain.Addresses {
		fmt.Fprintf(stdout, "  endpoint %s host=%s known_before_contact=%v post_response=%v causality=%s\n",
			a.Addr, a.Host, a.KnownBeforeContact, a.PostResponse, a.Causality)
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
