package parser

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/stretchr/testify/assert"
)

func TestParserCommit(t *testing.T) {
	t.Parallel()
	testCases := []parserTestCase{
		{
			text:     "anyface eagle 1 commit",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     "Anyface, Eagle 1, COMMIT.",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     TestCallsign + ", eagle 1 commit north group",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     TestCallsign + ", eagle 1 commits",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     TestCallsign + ", eagle 1 committed",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     TestCallsign + ", eagle 1 is committing",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		// Possible mishearings of "commit"
		{
			text:     TestCallsign + ", eagle 1 comet",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     TestCallsign + ", eagle 1 summit",
			expected: &brevity.CommitRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface commit",
			expected: &brevity.CommitRequest{},
		},
	}
	runParserTestCases(t, New(TestCallsign, []string{}, true), testCases, func(t *testing.T, test parserTestCase, request any) {
		t.Helper()
		assert.Equal(t, test.expected, request)
	})
}

func TestParserIgnoresCommitWithoutControllerCallsign(t *testing.T) {
	t.Parallel()
	p := New(TestCallsign, []string{}, true)
	assert.Nil(t, p.Parse("eagle 1 commit"))
}

func TestParserDoesNotConfuseRadioCheckWithCommit(t *testing.T) {
	t.Parallel()
	testCases := []parserTestCase{
		{
			text:     "anyface eagle 1 comm",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface eagle 1 comm check",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface eagle 1 comms check",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface eagle 1 commscheck",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface eagle 1 commshack",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
		{
			text:     "anyface eagle 1 communications check",
			expected: &brevity.RadioCheckRequest{Callsign: "eagle 1"},
		},
	}
	runParserTestCases(t, New(TestCallsign, []string{}, true), testCases, func(t *testing.T, test parserTestCase, request any) {
		t.Helper()
		assert.Equal(t, test.expected, request)
	})
}
