package internal

import (
	"testing"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/gorse-io/gorse/common/expression"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v3"
)

type PipelineTestSuite struct {
	baseTestSuite
}

func TestPipeline(t *testing.T) {
	suite.Run(t, new(PipelineTestSuite))
}

func (s *PipelineTestSuite) SetupTest() {
	original := s.master.Config.Recommend
	// Configuration writes schedule training. Disable it for these CLI-only tests.
	s.master.Config.Recommend.Collaborative.Type = "none"
	s.master.Config.Recommend.Ranker.Type = "none"
	s.master.Config.Recommend.Ranker.RerankerAPI.AuthToken = "reranker-secret"
	s.master.Config.Recommend.Ranker.DecisionAPI.AuthToken = "decision-secret"
	s.master.Config.Recommend.Ranker.RerankerAPI.Model = "keep-model"
	s.master.Config.Recommend.Ranker.DecisionAPI.StateTemplate = "keep-state"
	s.T().Cleanup(func() {
		s.master.Config.Recommend = original
	})
}

func (s *PipelineTestSuite) TestGet() {
	var fields map[string]any
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: &fields, Deep: true})
	s.Require().NoError(err)
	s.Require().NoError(decoder.Decode(s.master.Config.Recommend))

	data, err := yaml.Marshal(fields)
	s.Require().NoError(err)
	out, err := s.Command("pipeline", "get")
	s.Require().NoError(err)
	s.YAMLEq(string(data), out)
}

func (s *PipelineTestSuite) TestPipeline() {
	expected := s.master.Config.Recommend

	out, err := s.Command("pipeline", "update", "--cache-size=123")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.CacheSize = 123
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "update", "--cache-expire=1h2ns")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.CacheExpire = time.Hour + 2*time.Nanosecond
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "update", "--context-size=17")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.ContextSize = 17
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "update", "--active-user-ttl=7")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.ActiveUserTTL = 7
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "update", "--active-user-ttl=0")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.ActiveUserTTL = 0
	s.Equal(expected, s.master.Config.Recommend)

	_, err = s.Command("pipeline", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")
}

func (s *PipelineTestSuite) TestDataSource() {
	expected := s.master.Config.Recommend

	out, err := s.Command("pipeline", "data-source", "update", "--positive-feedback-type=like", "--positive-feedback-type=click")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.PositiveFeedbackTypes = []expression.FeedbackTypeExpression{{FeedbackType: "like"}, {FeedbackType: "click"}}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--positive-feedback-type=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.PositiveFeedbackTypes = []expression.FeedbackTypeExpression{}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--negative-feedback-type=dislike", "--negative-feedback-type=hide")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.NegativeFeedbackTypes = []expression.FeedbackTypeExpression{{FeedbackType: "dislike"}, {FeedbackType: "hide"}}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--negative-feedback-type=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.NegativeFeedbackTypes = []expression.FeedbackTypeExpression{}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--read-feedback-type=read", "--read-feedback-type=view")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.ReadFeedbackTypes = []expression.FeedbackTypeExpression{{FeedbackType: "read"}, {FeedbackType: "view"}}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--read-feedback-type=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.ReadFeedbackTypes = []expression.FeedbackTypeExpression{}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--positive-feedback-ttl=3")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.PositiveFeedbackTTL = 3
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--positive-feedback-ttl=0")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.PositiveFeedbackTTL = 0
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--item-ttl=2")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.ItemTTL = 2
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "data-source", "update", "--item-ttl=0")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.DataSource.ItemTTL = 0
	s.Equal(expected, s.master.Config.Recommend)

	_, err = s.Command("pipeline", "data-source", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")

	out, err = s.Command("pipeline", "data-source", "get")
	s.Require().NoError(err)
	s.YAMLEq(`positive_feedback_types: []
negative_feedback_types: []
read_feedback_types: []
positive_feedback_ttl: 0
item_ttl: 0`, out)
}

func (s *PipelineTestSuite) TestSearch() {
	expected := s.master.Config.Recommend

	out, err := s.Command("pipeline", "search", "update", "--column=item.Labels.title", "--column=item.Labels.body")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Search.Columns = []string{"item.Labels.title", "item.Labels.body"}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "search", "update", "--column=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Search.Columns = []string{}
	s.Equal(expected, s.master.Config.Recommend)

	_, err = s.Command("pipeline", "search", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")

	out, err = s.Command("pipeline", "search", "get")
	s.Require().NoError(err)
	s.YAMLEq(`columns: []`, out)
}

func (s *PipelineTestSuite) TestRanker() {
	expected := s.master.Config.Recommend

	out, err := s.Command("pipeline", "ranker", "update", "--type=none")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.Type = "none"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--type=fm")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.Type = "fm"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--recommender=latest", "--recommender=item-to-item/first")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.Recommenders = []string{"latest", "item-to-item/first"}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--cache-expire=2h3ns")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.CacheExpire = 2*time.Hour + 3*time.Nanosecond
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--fit-period=3h4ns")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.FitPeriod = 3*time.Hour + 4*time.Nanosecond
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--fit-epoch=2")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.FitEpoch = 2
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--optimize-period=4h5ns")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.OptimizePeriod = 4*time.Hour + 5*time.Nanosecond
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--optimize-period=0s")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.OptimizePeriod = 0
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--optimize-trials=2")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.OptimizeTrials = 2
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--early-stopping-patience=3")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.EarlyStopping.Patience = 3
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--early-stopping-patience=0")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.EarlyStopping.Patience = 0
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-url=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.URL = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-model=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.Model = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-auth-token=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.AuthToken = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-query-template=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.QueryTemplate = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-document-template=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.DocumentTemplate = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--decision-url=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.DecisionAPI.URL = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--decision-model=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.DecisionAPI.Model = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--decision-auth-token=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.DecisionAPI.AuthToken = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--decision-state-template=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.DecisionAPI.StateTemplate = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--decision-instructions-template=updated")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.DecisionAPI.InstructionsTemplate = "updated"
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "update", "--reranker-model=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Ranker.RerankerAPI.Model = ""
	s.Equal(expected, s.master.Config.Recommend)

	_, err = s.Command("pipeline", "ranker", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")

	_, err = s.Command("pipeline", "ranker", "update", "--recommender=")
	s.Require().ErrorContains(err, "ranker.recommenders must not be empty")
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "ranker", "get")
	s.Require().NoError(err)
	var fields map[string]any
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: &fields, Deep: true})
	s.Require().NoError(err)
	s.Require().NoError(decoder.Decode(expected.Ranker))
	data, err := yaml.Marshal(fields)
	s.Require().NoError(err)
	s.YAMLEq(string(data), out)
}

func (s *PipelineTestSuite) TestFallback() {
	expected := s.master.Config.Recommend

	out, err := s.Command("pipeline", "fallback", "update", "--recommender=item-to-item/first", "--recommender=latest")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Fallback.Recommenders = []string{"item-to-item/first", "latest"}
	s.Equal(expected, s.master.Config.Recommend)

	out, err = s.Command("pipeline", "fallback", "update", "--recommender=")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.Fallback.Recommenders = []string{}
	s.Equal(expected, s.master.Config.Recommend)

	_, err = s.Command("pipeline", "fallback", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")

	out, err = s.Command("pipeline", "fallback", "get")
	s.Require().NoError(err)
	s.YAMLEq(`recommenders: []`, out)
}

func (s *PipelineTestSuite) TestReplacement() {
	expected := s.master.Config.Recommend.Replacement

	out, err := s.Command("pipeline", "replacement", "update", "--enable-replacement=true")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.EnableReplacement = true
	s.Equal(expected, s.master.Config.Recommend.Replacement)

	out, err = s.Command("pipeline", "replacement", "update", "--positive-replacement-decay=0.9")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.PositiveReplacementDecay = 0.9
	s.Equal(expected, s.master.Config.Recommend.Replacement)

	out, err = s.Command("pipeline", "replacement", "update", "--read-replacement-decay=0.7")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.ReadReplacementDecay = 0.7
	s.Equal(expected, s.master.Config.Recommend.Replacement)

	out, err = s.Command("pipeline", "replacement", "update", "--enable-replacement=false")
	s.Require().NoError(err)
	s.Equal("Pipeline settings updated.\n", out)
	expected.EnableReplacement = false
	s.Equal(expected, s.master.Config.Recommend.Replacement)

	_, err = s.Command("pipeline", "replacement", "update", "--endpoint=http://127.0.0.1:1", "--api-key=unused")
	s.Require().EqualError(err, "no changes supplied")

	out, err = s.Command("pipeline", "replacement", "get")
	s.Require().NoError(err)
	s.YAMLEq(`enable_replacement: false
positive_replacement_decay: 0.9
read_replacement_decay: 0.7`, out)
}

func (s *PipelineTestSuite) TestRedactedSecrets() {
	s.master.Config.Master.DashboardRedacted = true
	_, err := s.Command("pipeline", "update", "--cache-size=211")
	s.Require().NoError(err)
	actual := s.master.Config.Recommend
	s.Equal("reranker-secret", actual.Ranker.RerankerAPI.AuthToken)
	s.Equal("decision-secret", actual.Ranker.DecisionAPI.AuthToken)
	s.Equal(211, actual.CacheSize)
}
