// Code generated from API 1.60.1, SHA-256 1d10ec4ef53b4001917d1ed659df47cc4ad2fca92523916289edfa8463280230; DO NOT EDIT.

package adanos

import "encoding/json"

// CompareLimitError: Error `400` for a compare request with no entry or more than 10.
type CompareLimitError struct {
	// Detail: Error details.
	Detail CompareLimitErrorDetail `json:"detail"`
}

// CompareLimitErrorDetail: Details of a compare request with no entry or more than 10.
type CompareLimitErrorDetail struct {
	// Error: Short name of the error, such as `too_many_tickers`.
	Error string `json:"error"`
	// ItemName: Kind of entry: `ticker` or `symbol`.
	ItemName string `json:"item_name"`
	// MaxItems: Maximum number of entries that a compare request accepts.
	MaxItems int64 `json:"max_items"`
	// Message: Error message.
	Message string `json:"message"`
}

// CompareResponse: Reddit comparison of several stocks and ETFs.
type CompareResponse struct {
	// PeriodDays: Number of days in the period, `from` and `to` included. Without `from`, the period has 7 days.
	PeriodDays int64 `json:"period_days"`
	// Stocks: Stocks and ETFs, highest `buzz_score` first. The API sorts ties by ticker in ascending order.
	Stocks []CompareStockItem `json:"stocks"`
}

// CompareStockItem: A stock or ETF in the comparison.
type CompareStockItem struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The value is the same on `/trending`, `/stock/{ticker}`, `/compare` and `/search` for the same ticker and period.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when the stock has no mentions in the period.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It is empty when the stock has no mentions in the period. Otherwise it has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct posts in the period. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// CryptoCompareResponse: Comparison of several tokens.
type CryptoCompareResponse struct {
	// PeriodDays: Number of days in the period, `from` and `to` included. Without `from`, the period has 7 days.
	PeriodDays int64 `json:"period_days"`
	// Tokens: Tokens, highest `buzz_score` first. The API sorts ties by symbol in ascending order.
	Tokens []CryptoCompareTokenItem `json:"tokens"`
}

// CryptoCompareTokenItem: One token in a comparison.
type CryptoCompareTokenItem struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. It is `0.0` when the entry has no mentions in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// Name: Token name. It is `null` for an unsupported symbol.
	Name *string `json:"name,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when the entry has no mentions in the period.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It is empty when the entry has no mentions in the period. Otherwise it has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct posts. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// CryptoDailyTrendItem: Reddit activity of the token on one UTC day.
type CryptoDailyTrendItem struct {
	// BearishPct: Percent of the day's rated mentions labeled `negative`. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the day's rated mentions labeled `positive`. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score of the UTC day. It is `null` until the API stores the day's score. The activity fields are filled before that.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Date: UTC day, as `YYYY-MM-DD`. Format: date.
	Date string `json:"date"`
	// Mentions: Number of mentions on the UTC day, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the day's rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
}

// CryptoHealthResponse: Health of the Reddit Crypto platform.
type CryptoHealthResponse struct {
	// Error: Error message when the platform is unhealthy.
	Error *string `json:"error,omitempty"`
	// Scheduler: Status of data collection.
	Scheduler *CryptoSchedulerStatus `json:"scheduler,omitempty"`
	// Service: Identifier of the platform, always `reddit-crypto`.
	Service *string `json:"service,omitempty"`
	// Status: `unhealthy` when the database cannot be read, otherwise `healthy`.
	Status string `json:"status"`
	// TokensTracked: Number of distinct symbols that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TokensTracked *int64 `json:"tokens_tracked,omitempty"`
	// TotalMentions: Number of mentions that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TotalMentions *int64 `json:"total_mentions,omitempty"`
	// Version: API version.
	Version *string `json:"version,omitempty"`
}

// CryptoMarketSentimentDriver: One of the top 5 tokens in the Reddit Crypto market sentiment.
type CryptoMarketSentimentDriver struct {
	// BuzzScore: Buzz Score of the token in the period, as on `/trending`.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the token's rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
}

// CryptoMarketSentimentResponse: Reddit Crypto market sentiment across all tracked tokens.
type CryptoMarketSentimentResponse struct {
	// ActiveSymbols: Number of distinct tokens with at least one mention across the whole period. It replaces the deprecated `active_tickers`, which has the same value.
	ActiveSymbols int64 `json:"active_symbols"`
	// ActiveTickers: Deprecated copy of `active_symbols`. Use `active_symbols` instead.
	// Deprecated: Retained for API compatibility.
	ActiveTickers int64 `json:"active_tickers"`
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score of all crypto discussion on Reddit in the period, measured against the platform's activity in the 90 UTC days before the period's last day. About 50 is normal, 65 is high and 80 or more is unusually high. The weights are volume 45%, breadth 25%, engagement 15% and change 15%. Change compares the period with the equally long period before it. The volume part counts weighted mentions. Breadth grows with the number of active tokens and the subreddit spread. Engagement is upvotes per weighted mention. When the period ends today, the rest of the day counts like that of a usual day: the median workday of the 28 days before, or on Saturday and Sunday the median weekend day. Sentiment does not change the score. For a period with volume, the baseline is a set of windows as long as the period. One window ends on each of these 90 days. Only full windows count. If the platform's data is too short for 7 full windows, the score covers the longest period with the same last day that has them, if that period and its 7 windows have volume. All other fields cover the whole period. If fewer than 7 of these windows have volume, the API instead computes the score like the Buzz Score of a stock, from the platform's totals. That score includes the subreddit spread.
	BuzzScore *float64 `json:"buzz_score"`
	// Drivers: Top 5 tokens of this platform's `/trending` in the period, with the same `buzz_score`, `mentions` and `sentiment_score`. The list is shorter when fewer tokens have activity.
	Drivers []CryptoMarketSentimentDriver `json:"drivers,omitempty"`
	// Mentions: Number of Reddit mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount int64 `json:"negative_count"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount int64 `json:"neutral_count"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount int64 `json:"positive_count"`
	// SentimentScore: Average sentiment score of all rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions in the period, upvotes minus downvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Market Buzz Score of each UTC day, oldest first, ending with the `to` day. Each value measures its day against the 90 UTC days before that day, so it does not change with the period. It has one value per day of the period but at least 7 values; for a period without activity it can be empty. For a period shorter than 7 days, the first values cover the days before `from`. The last value covers today so far when the period ends today, and counts the rest of the day as usual.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct Reddit posts in the period. A post and its comments count once in the whole period, not once per UTC day.
	UniquePosts int64 `json:"unique_posts"`
}

// CryptoRawMentionItem: One raw Reddit mention of the token.
type CryptoRawMentionItem struct {
	// Author: Public Reddit user name, if collected. Treat it as personal data.
	Author *string `json:"author,omitempty"`
	// CommentID: ID of the Reddit comment. It is `null` when the mention comes from the post itself.
	CommentID *string `json:"comment_id,omitempty"`
	// CreatedUTC: UTC time when the post or comment was written. It ends in `Z`. Format: date-time.
	CreatedUTC string `json:"created_utc"`
	// IsInherited: `true` when the mention is an inherited thread-context mention. Its symbol then comes from the post or comment it replies to, not from its own text.
	IsInherited bool `json:"is_inherited"`
	// PostID: ID of the Reddit post.
	PostID *string `json:"post_id,omitempty"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit *string `json:"subreddit,omitempty"`
	// TextSnippet: Stored text snippet of the mention. Before detection and storage, the collector removes URLs, link targets, Markdown images and bare domains. Link labels and code spans stay. Token names spelled like a domain, such as `io.net`, stay. Mentions stored before a change to these cleanup rules keep their older text.
	TextSnippet string `json:"text_snippet"`
	// Upvotes: Reddit score of the post or comment, upvotes minus downvotes.
	Upvotes int64 `json:"upvotes"`
}

// CryptoRawMentionsResponse: One page of the token's raw Reddit mentions.
type CryptoRawMentionsResponse struct {
	// Count: Number of matching mentions before `limit` and `offset`. It follows the `include_inherited` filter. `results` holds only the requested page.
	Count int64 `json:"count"`
	// PeriodDays: Number of days in the period.
	PeriodDays int64 `json:"period_days"`
	// Results: Mentions, newest first.
	Results []CryptoRawMentionItem `json:"results"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
}

// CryptoSchedulerStatus: Reddit Crypto data collection status.
type CryptoSchedulerStatus struct {
	// ErrorCount: Number of failed collection cycles.
	ErrorCount *int64 `json:"error_count,omitempty"`
	// LastScrape: UTC time when the last collection cycle ended, in ISO 8601. It is `null` if no collection cycle has run.
	LastScrape *string `json:"last_scrape,omitempty"`
	// Note: Extra status note, such as why collection is not running.
	Note *string `json:"note,omitempty"`
	// Running: `true` while the collector marks itself as running and has sent a heartbeat within the last 90 minutes. A collector that stops cleanly makes it `false` at once.
	Running bool `json:"running"`
	// ScrapeCount: Number of collection cycles.
	ScrapeCount *int64 `json:"scrape_count,omitempty"`
	// SuccessRate: Successful cycles divided by `scrape_count`, from 0 to 1.
	SuccessRate *float64 `json:"success_rate,omitempty"`
	// TimedOutScrapeThreads: Old counter, kept for response compatibility. Current collectors report `0`.
	TimedOutScrapeThreads *int64 `json:"timed_out_scrape_threads,omitempty"`
}

// CryptoSearchItem: One token that matches the search.
type CryptoSearchItem struct {
	// Aliases: Other names the search matches.
	Aliases []string `json:"aliases,omitempty"`
	// MarketCapRank: Market cap rank of the token, if known.
	MarketCapRank *int64 `json:"market_cap_rank,omitempty"`
	// MarketCapUsd: Market cap of the token in USD, if known.
	MarketCapUsd *float64 `json:"market_cap_usd,omitempty"`
	// Name: Token name.
	Name string `json:"name"`
	// Summary: Reddit activity of the last 7 UTC days.
	Summary CryptoSearchSummary `json:"summary"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
}

// CryptoSearchResponse: Result of a token search.
type CryptoSearchResponse struct {
	// Count: Number of matches before `limit`.
	Count int64 `json:"count"`
	// PeriodDays: Number of days the `summary` covers. It is always 7.
	PeriodDays int64 `json:"period_days"`
	// Query: Search query as sent.
	Query string `json:"query"`
	// Results: Matches in sort order, at most `limit`.
	Results []CryptoSearchItem `json:"results"`
}

// CryptoSearchSummary: Short summary of the token's Reddit activity in the last 7 UTC days.
type CryptoSearchSummary struct {
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the last 7 UTC days, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
}

// CryptoStatsResponse: Size of the Reddit Crypto dataset.
type CryptoStatsResponse struct {
	// MentionsToday: Number of mentions written since 00:00 UTC today.
	MentionsToday *int64 `json:"mentions_today,omitempty"`
	// SupportedTokens: Number of active reference tokens. It does not count inactive tokens. The API detects no new mentions of an inactive token, but `/token/{symbol}` still returns its stored data.
	SupportedTokens int64 `json:"supported_tokens"`
	// TotalMentions: Number of Reddit Crypto mentions, all time.
	TotalMentions int64 `json:"total_mentions"`
	// UniqueTokens: Number of tokens with at least one mention.
	UniqueTokens int64 `json:"unique_tokens"`
	// UniqueTokensToday: Number of tokens with mentions written since 00:00 UTC today.
	UniqueTokensToday *int64 `json:"unique_tokens_today,omitempty"`
}

// CryptoSubredditCount: Activity of the token in one subreddit in the period.
type CryptoSubredditCount struct {
	// BuzzScore: Buzz Score of the token in this subreddit in the period. It uses only mentions and engagement, not the other parts of the Buzz Score.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Count: Deprecated copy of `mentions`. Use `mentions` instead.
	// Deprecated: Retained for API compatibility.
	Count int64 `json:"count"`
	// Mentions: Number of mentions in the subreddit, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the token's rated mentions in this subreddit in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit string `json:"subreddit"`
}

// CryptoSubredditTokenDay: Mentions of one asset in one subreddit on one UTC day.
type CryptoSubredditTokenDay struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// Date: UTC day, as `YYYY-MM-DD`. Format: date.
	Date string `json:"date"`
	// ExplicitMentions: Number of mentions that name the asset in the text of the post or comment.
	ExplicitMentions int64 `json:"explicit_mentions"`
	// InheritedMentions: Number of inherited thread-context mentions. These are replies that name no asset themselves. Their direct parent names only this asset.
	InheritedMentions int64 `json:"inherited_mentions"`
	// Mentions: Number of mentions. It is `explicit_mentions` plus `inherited_mentions`.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Lowercase subreddit name without `r/`.
	Subreddit string `json:"subreddit"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
	// TotalUpvotes: Sum of the Reddit scores of these mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// UniquePosts: Number of distinct posts with these mentions. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// CryptoTokenSentiment: Detailed Reddit sentiment of one token.
type CryptoTokenSentiment struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// DailyTrend: Mentions, sentiment and Buzz Score of each UTC day in the period, newest first. A day without mentions has no entry. A mention counts on the UTC day it was written, even when the API stores it later, as long as `/mentions` still covers that day.
	DailyTrend []CryptoDailyTrendItem `json:"daily_trend,omitempty"`
	// Found: `true` when this platform has data for the asset in the period. It is `false` when the asset is supported but has no data in the period. For an unsupported asset, the API returns `404` with the error code `unsupported_symbol`. This field is deprecated. The v2 API drops it. Use `buzz_score` instead, which is `null` when the asset has no data in the period.
	// Deprecated: Retained for API compatibility.
	Found bool `json:"found"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions *int64 `json:"mentions,omitempty"`
	// Name: Token name.
	Name *string `json:"name,omitempty"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount *int64 `json:"negative_count,omitempty"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount *int64 `json:"neutral_count,omitempty"`
	// PeriodDays: Number of days in the period.
	PeriodDays *int64 `json:"period_days,omitempty"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount *int64 `json:"positive_count,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount *int64 `json:"subreddit_count,omitempty"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
	// TopMentions: Top 10 explicit mentions in the period, ranked by upvotes, then recency. Inherited thread-context mentions are left out.
	TopMentions []CryptoTopMention `json:"top_mentions,omitempty"`
	// TopSubreddits: Top 5 subreddits by mentions across the period, inherited thread-context mentions included. Each day counts the same mentions as the total. Ties are alphabetical. Mentions without a subreddit count under `unknown`, together with mentions in r/unknown. If only counts are available for part of a subreddit's history, its scores are `null`.
	TopSubreddits []CryptoSubredditCount `json:"top_subreddits,omitempty"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// UniquePosts: Number of distinct posts. A post and its comments count once.
	UniquePosts *int64 `json:"unique_posts,omitempty"`
}

// CryptoTopMention: One of the token's top Reddit mentions by engagement.
type CryptoTopMention struct {
	// CreatedUTC: UTC time when the post or comment was written. Format: date-time.
	CreatedUTC string `json:"created_utc"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit *string `json:"subreddit,omitempty"`
	// TextSnippet: Text snippet of the mention, at most 500 characters long.
	TextSnippet string `json:"text_snippet"`
	// Upvotes: Reddit score of the post or comment, upvotes minus downvotes.
	Upvotes int64 `json:"upvotes"`
}

// CryptoTrendingToken: A token in the Reddit Crypto trending list.
type CryptoTrendingToken struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// Name: Token name.
	Name *string `json:"name,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// Symbol: Crypto symbol, such as `BTC`.
	Symbol string `json:"symbol"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct posts. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// DailyTrendItem: Mentions, sentiment and Buzz Score of one UTC day.
type DailyTrendItem struct {
	// BearishPct: Percent of the day's rated mentions labeled `negative`. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the day's rated mentions labeled `positive`. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score of the UTC day. It is `null` until the API stores the day's score. The activity fields are filled before that.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Date: UTC day, as `YYYY-MM-DD`. Format: date.
	Date string `json:"date"`
	// Mentions: Number of mentions on the UTC day.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the day's rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
}

// ErrorResponse: Error with a message.
type ErrorResponse struct {
	// Detail: Error message.
	Detail string `json:"detail"`
}

// HTTPValidationError: Error `422` for invalid input.
type HTTPValidationError struct {
	// Detail: One entry per invalid input.
	Detail []ValidationError `json:"detail,omitempty"`
}

// HealthResponse: Health of the platform.
type HealthResponse struct {
	// Error: Error message when the platform is unhealthy.
	Error *string `json:"error,omitempty"`
	// Scheduler: Status of data collection.
	Scheduler *SchedulerStatus `json:"scheduler,omitempty"`
	// Service: Identifier of the platform, such as `reddit-stocks` or `news-stocks`.
	Service *string `json:"service,omitempty"`
	// Status: `unhealthy` when the database cannot be read, otherwise `healthy`.
	Status string `json:"status"`
	// TickersTracked: Number of distinct tickers that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TickersTracked *int64 `json:"tickers_tracked,omitempty"`
	// TotalMentions: Number of mentions that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TotalMentions *int64 `json:"total_mentions,omitempty"`
	// Version: API version.
	Version *string `json:"version,omitempty"`
}

// HistoricalLimitError: Error `403` for a period that reaches further back than the plan allows.
type HistoricalLimitError struct {
	// Detail: Error details.
	Detail HistoricalLimitErrorDetail `json:"detail"`
}

// HistoricalLimitErrorDetail: Details of a period that reaches further back than the plan allows.
type HistoricalLimitErrorDetail struct {
	// AccountType: Plan of the API key: `free`, `plus`, `hobby`, `professional` or `premium`.
	AccountType string `json:"account_type"`
	// EnforcedQuantity: What the API checked against the plan limit, such as `lookback_days`.
	EnforcedQuantity *string `json:"enforced_quantity,omitempty"`
	// Error: Short name of the error.
	Error string `json:"error"`
	// MaxDays: Maximum number of days of history that the plan allows.
	MaxDays int64 `json:"max_days"`
	// Message: Error message.
	Message string `json:"message"`
	// RequestedDays: Number of days the request reaches back, today included.
	RequestedDays int64 `json:"requested_days"`
}

// InvalidPeriodError: Error `422` for an invalid period.
type InvalidPeriodError struct {
	// Detail: Error details.
	Detail InvalidPeriodErrorDetail `json:"detail"`
}

// InvalidPeriodErrorDetail: Details of an invalid period.
type InvalidPeriodErrorDetail struct {
	// AvailableSince: First UTC day with public data on the platform or endpoint.
	AvailableSince *string `json:"available_since,omitempty"`
	// Error: Short name of the error.
	Error string `json:"error"`
	// Field: Name of the invalid query parameter.
	Field *string `json:"field,omitempty"`
	// MaxDays: Maximum number of days that the endpoint accepts.
	MaxDays *int64 `json:"max_days,omitempty"`
	// Message: Error message.
	Message string `json:"message"`
	// PeriodFrom: First UTC day of the resolved period.
	PeriodFrom *string `json:"period_from,omitempty"`
	// PeriodTo: Last UTC day of the resolved period.
	PeriodTo *string `json:"period_to,omitempty"`
	// Platform: Platform of the endpoint, such as `reddit`.
	Platform *string `json:"platform,omitempty"`
	// RequestedDays: Number of days in the requested period.
	RequestedDays *int64 `json:"requested_days,omitempty"`
	// RetentionFrom: First UTC day the endpoint still keeps.
	RetentionFrom *string `json:"retention_from,omitempty"`
	// Today: Current UTC day of the check.
	Today *string `json:"today,omitempty"`
	// Value: Value of the invalid query parameter.
	Value json.RawMessage `json:"value,omitempty"`
}

// InvalidSearchParametersError: Error `422` for invalid search parameters.
type InvalidSearchParametersError struct {
	// Detail: The unsupported parameters. When `q` holds nothing but `$` and spaces, it is a message instead.
	Detail json.RawMessage `json:"detail"`
}

// InvalidSearchParametersErrorDetail: Details of search parameters the endpoint does not support.
type InvalidSearchParametersErrorDetail struct {
	// Error: Short name of the error.
	Error string `json:"error"`
	// Message: Error message.
	Message string `json:"message"`
	// UnsupportedParameters: Query parameters the search does not support.
	UnsupportedParameters []string `json:"unsupported_parameters"`
}

// NewsCompareResponse: Comparison of stocks and ETFs on News.
type NewsCompareResponse struct {
	// PeriodDays: Number of days in the period, `from` and `to` included. Without `from`, the period has 7 days.
	PeriodDays int64 `json:"period_days"`
	// Stocks: Stocks and ETFs, highest `buzz_score` first. The API sorts ties by ticker in ascending order.
	Stocks []NewsCompareStockItem `json:"stocks"`
}

// NewsCompareStockItem: A stock or ETF in a News comparison.
type NewsCompareStockItem struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. It is `0.0` when the entry has no mentions in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of mentions in the period. An article counts once per company, even when it names several of the company's securities. Repeated copies of one article from one source count once. Copies from other sources count separately. An article that names the company without assessing it counts here and in `source_count`, `trend` and the Buzz Score. It does not count in the sentiment fields.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SourceCount: Number of distinct sources with mentions in the period. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount int64 `json:"source_count"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when the entry has no mentions in the period.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It is empty when the entry has no mentions in the period. Otherwise it has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
}

// NewsMarketSentimentDriver: One of the top 5 stocks in the News market sentiment.
type NewsMarketSentimentDriver struct {
	// BuzzScore: Buzz Score of the stock in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the stock's rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Company key of the stock, such as `AAPL`.
	Ticker string `json:"ticker"`
}

// NewsMarketSentimentResponse: News market sentiment across all tracked stocks.
type NewsMarketSentimentResponse struct {
	// ActiveTickers: Number of tickers with mentions in the period.
	ActiveTickers int64 `json:"active_tickers"`
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score of all stock coverage in the news in the period, measured against the platform's activity in the 90 UTC days before the period's last day. About 50 is normal, 65 is high and 80 or more is unusually high. The weights are volume 45%, breadth 25%, engagement 15% and change 15%. Change compares the period with the equally long period before it. News has no engagement, so the API drops that part and scales the other weights to 100. Volume, breadth and change weigh 45/85, 25/85 and 15/85, about 53%, 29% and 18%. The volume part counts mentions. Breadth grows with the number of active tickers and the source spread. The source spread counts only in breadth, with no separate multiplier. When the period ends today, the rest of the day counts like that of a usual day: the median workday of the 28 days before, or on Saturday and Sunday the median weekend day. Sentiment does not change the score. For a period with volume, the baseline is a set of windows as long as the period. One window ends on each of these 90 days. Only full windows count. If the platform's data is too short for 7 full windows, the score covers the longest period with the same last day that has them, if that period and its 7 windows have volume. All other fields cover the whole period. If fewer than 7 of these windows have volume, the API instead computes the score like the Buzz Score of a stock, from the platform's totals. That score includes the source spread.
	BuzzScore *float64 `json:"buzz_score"`
	// Drivers: Top 5 stocks of this platform's `/trending` in the period, with the same `buzz_score`, `mentions` and `sentiment_score`. The list is shorter when fewer stocks have activity.
	Drivers []NewsMarketSentimentDriver `json:"drivers,omitempty"`
	// Mentions: Number of mentions of all stocks in the period.
	Mentions int64 `json:"mentions"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` instead, which is a share of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	NegativeCount int64 `json:"negative_count"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct` and `bearish_pct` instead, which are shares of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	NeutralCount int64 `json:"neutral_count"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` instead, which is a share of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	PositiveCount int64 `json:"positive_count"`
	// SentimentScore: Average sentiment score of all rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SourceCount: Number of distinct sources in the period. Each source counts once in the whole period, not once per UTC day. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount int64 `json:"source_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Market Buzz Score of each UTC day, oldest first, ending with the `to` day. Each value measures its day against the 90 UTC days before that day, so it does not change with the period. It has one value per day of the period but at least 7 values; for a period without activity it can be empty. For a period shorter than 7 days, the first values cover the days before `from`. The last value covers today so far when the period ends today, and counts the rest of the day as usual.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueArticles: Number of distinct articles in the period. Each article counts once in the whole period, even when it names several stocks.
	UniqueArticles int64 `json:"unique_articles"`
}

// NewsRawMentionItem: One stored article that mentions the stock.
type NewsRawMentionItem struct {
	// ArticleID: Article hash of the stored article, a 64-character hex string. Repeated copies of one article from one source share it.
	ArticleID *string `json:"article_id,omitempty"`
	// Author: Author or byline published with the article, if known.
	Author *string `json:"author,omitempty"`
	// CreatedUTC: UTC time when the article was published, if known.
	CreatedUTC *string `json:"created_utc,omitempty"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It is `null` when the article names the company without assessing it. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish. It is `null` when the article names the company without assessing it.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Source: Source ID of the article, usually its publisher. The `source` filter of the trending endpoints uses the same IDs.
	Source string `json:"source"`
	// Summary: Summary of the article.
	Summary *string `json:"summary,omitempty"`
	// TextSnippet: Stored snippet of the article. It is the start of the article, at most 1500 characters, cut at a word boundary when possible.
	TextSnippet string `json:"text_snippet"`
	// Title: Title of the article.
	Title *string `json:"title,omitempty"`
	// URL: URL of the article.
	URL *string `json:"url,omitempty"`
}

// NewsRawMentionsResponse: A page of the stored mentions of one stock or ETF.
type NewsRawMentionsResponse struct {
	// Count: Number of matching mentions before `limit` and `offset`. `results` holds only the requested page.
	Count int64 `json:"count"`
	// PeriodDays: Number of days in the period.
	PeriodDays int64 `json:"period_days"`
	// Results: Articles, newest first.
	Results []NewsRawMentionItem `json:"results"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
}

// NewsSearchResponse: Results of a News search.
type NewsSearchResponse struct {
	// Count: Number of matches before `limit`.
	Count int64 `json:"count"`
	// PeriodDays: Number of days the `summary` covers. It is always 7.
	PeriodDays int64 `json:"period_days"`
	// Query: Search query as sent.
	Query string `json:"query"`
	// Results: Matches in sort order, at most `limit`.
	Results []NewsSearchResultItem `json:"results"`
}

// NewsSearchResultItem: A stock or ETF that matches the search.
type NewsSearchResultItem struct {
	// Aliases: Terms News matches in articles. Context checks decide whether a match counts.
	Aliases []string `json:"aliases,omitempty"`
	// Country: Country of the company's headquarters.
	Country *string `json:"country,omitempty"`
	// Exchange: Exchange of the listing, such as `NYSE` or `NASDAQ`. It is `Unknown` when the exchange is not known.
	Exchange *string `json:"exchange,omitempty"`
	// Name: Company or ETF name.
	Name string `json:"name"`
	// Sector: Sector of the company.
	Sector *string `json:"sector,omitempty"`
	// Summary: News activity of the last 7 UTC days.
	Summary NewsSearchSummary `json:"summary"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// Type: Asset type, such as `Stock` or `ETF`. It defaults to `Stock`.
	Type *string `json:"type,omitempty"`
}

// NewsSearchSummary: News activity of a match in the last 7 UTC days.
type NewsSearchSummary struct {
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the last 7 UTC days. An article counts once per company, even when it names several of the company's securities. Repeated copies of one article from one source count once. Copies from other sources count separately. An article that names the company without assessing it counts here and in `source_count`, `trend` and the Buzz Score. It does not count in the sentiment fields.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
}

// NewsSourceCount: A source of the stock's mentions, with its metrics in the period.
type NewsSourceCount struct {
	// BuzzScore: Buzz Score of the stock in this source's articles in the period. It uses only mentions, not the other parts of the Buzz Score. It is `null` when the stored daily data does not cover all mentions of this source.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Count: Deprecated copy of `mentions`. Use `mentions` instead.
	// Deprecated: Retained for API compatibility.
	Count int64 `json:"count"`
	// Mentions: Number of mentions from this source in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of this source's rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention or when the stored daily data does not cover all mentions of this source.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Source: Source ID, usually of one publisher. The `source` filter of the trending endpoints uses the same IDs.
	Source string `json:"source"`
}

// NewsStatsResponse: Size of the News dataset.
type NewsStatsResponse struct {
	// MentionsToday: Number of mentions from articles published since 00:00 UTC today.
	MentionsToday *int64 `json:"mentions_today,omitempty"`
	// SupportedTickers: Number of company and ETF keys that News Stocks supports.
	SupportedTickers int64 `json:"supported_tickers"`
	// TotalMentions: Number of news mentions, all time.
	TotalMentions int64 `json:"total_mentions"`
	// UniqueTickers: Number of distinct tickers with stored mentions.
	UniqueTickers int64 `json:"unique_tickers"`
	// UniqueTickersToday: Number of distinct tickers with mentions from articles published since 00:00 UTC today.
	UniqueTickersToday *int64 `json:"unique_tickers_today,omitempty"`
}

// NewsStockSentiment: News activity and sentiment of one stock or ETF in the period.
type NewsStockSentiment struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// DailyTrend: Mentions, sentiment and Buzz Score of each UTC day in the period, newest first. A day without mentions has no entry.
	DailyTrend []DailyTrendItem `json:"daily_trend,omitempty"`
	// Found: `true` when this platform has data for the asset in the period. It is `false` when the asset is supported but has no data in the period. For an unsupported asset, the API returns `404` with the error code `unsupported_ticker`. This field is deprecated. The v2 API drops it. Use `buzz_score` instead, which is `null` when the asset has no data in the period.
	// Deprecated: Retained for API compatibility.
	Found bool `json:"found"`
	// Mentions: Number of mentions in the period. An article counts once per company, even when it names several of the company's securities. Repeated copies of one article from one source count once. Copies from other sources count separately. An article that names the company without assessing it counts here and in `source_count`, `trend` and the Buzz Score. It does not count in the sentiment fields.
	Mentions *int64 `json:"mentions,omitempty"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` instead, which is a share of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	NegativeCount *int64 `json:"negative_count,omitempty"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct` and `bearish_pct` instead, which are shares of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	NeutralCount *int64 `json:"neutral_count,omitempty"`
	// PeriodDays: Number of days in the period.
	PeriodDays *int64 `json:"period_days,omitempty"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` instead, which is a share of rated mentions, not of all mentions.
	// Deprecated: Retained for API compatibility.
	PositiveCount *int64 `json:"positive_count,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SourceCount: Number of distinct sources with mentions in the period. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount *int64 `json:"source_count,omitempty"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// TopMentions: The 10 newest mentions of the period, newest first. An article that names the company without assessing it has `null` in `sentiment_score` and `sentiment_label`.
	TopMentions []NewsTopMention `json:"top_mentions,omitempty"`
	// TopSources: Top 5 sources by mentions.
	TopSources []NewsSourceCount `json:"top_sources,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// Type: Type of the asset the key names: `stock` for a company or `etf` for an ETF. The `type` filter of `/trending` uses these values too. Every response of this endpoint has this field. The key itself never shows the type. Values: stock, etf.
	Type string `json:"type"`
}

// NewsTopMention: One article that mentions the stock.
type NewsTopMention struct {
	// CreatedUTC: UTC time when the article was published, as an ISO 8601 timestamp.
	CreatedUTC string `json:"created_utc"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It is `null` when the article names the company without assessing it. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish. It is `null` when the article names the company without assessing it.
	SentimentScore *float64 `json:"sentiment_score"`
	// Source: Source ID of the article, usually its publisher. The `source` filter of the trending endpoints uses the same IDs.
	Source string `json:"source"`
	// TextSnippet: Excerpt of the article.
	TextSnippet string `json:"text_snippet"`
}

// NewsTrendingCountry: A country in the News trending list.
type NewsTrendingCountry struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions of the sector's or country's stocks. The source spread and the trend part use the same sums.
	BuzzScore float64 `json:"buzz_score"`
	// Country: Name of the country.
	Country string `json:"country"`
	// Mentions: Number of mentions of the sector's or country's stocks in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions of the sector's or country's stocks, from -1 bearish to +1 bullish. Each rated mention counts once, so a stock with more of them weighs more. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score"`
	// SourceCount: Number of distinct sources with mentions in the period. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount int64 `json:"source_count"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`. With a `source` filter, the history counts only the mentions from that source.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct tickers with mentions in the period.
	UniqueTickers int64 `json:"unique_tickers"`
}

// NewsTrendingSector: A sector in the News trending list.
type NewsTrendingSector struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions of the sector's or country's stocks. The source spread and the trend part use the same sums.
	BuzzScore float64 `json:"buzz_score"`
	// Mentions: Number of mentions of the sector's or country's stocks in the period.
	Mentions int64 `json:"mentions"`
	// Sector: Name of the sector.
	Sector string `json:"sector"`
	// SentimentScore: Average sentiment score of the rated mentions of the sector's or country's stocks, from -1 bearish to +1 bullish. Each rated mention counts once, so a stock with more of them weighs more. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score"`
	// SourceCount: Number of distinct sources with mentions in the period. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount int64 `json:"source_count"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`. With a `source` filter, the history counts only the mentions from that source.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct tickers with mentions in the period.
	UniqueTickers int64 `json:"unique_tickers"`
}

// NewsTrendingStock: A stock or ETF in the News trending list.
type NewsTrendingStock struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of mentions in the period. An article counts once per company, even when it names several of the company's securities. Repeated copies of one article from one source count once. Copies from other sources count separately. An article that names the company without assessing it counts here and in `source_count`, `trend` and the Buzz Score. It does not count in the sentiment fields.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Only a mention that assesses the company is rated.
	SentimentScore *float64 `json:"sentiment_score"`
	// SourceCount: Number of distinct sources with mentions in the period. A source is usually one publisher, as in the `source` filter of the trending endpoints.
	SourceCount int64 `json:"source_count"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
}

// PolymarketCompareResponse: Comparison of stocks and ETFs on Polymarket.
type PolymarketCompareResponse struct {
	// PeriodDays: Number of days in the period, `from` and `to` included. Without `from`, the period has 7 days.
	PeriodDays int64 `json:"period_days"`
	// Stocks: Stocks and ETFs, highest `buzz_score` first. The API sorts ties by ticker in ascending order.
	Stocks []PolymarketCompareStockItem `json:"stocks"`
}

// PolymarketCompareStockItem: A stock or ETF in a Polymarket comparison.
type PolymarketCompareStockItem struct {
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. It is `null` when the stock has no trades and no price signal in the period.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. It is `null` when the stock has no trades and no price signal in the period.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name. It is `null` when the entry is not a company or ETF key.
	CompanyName *string `json:"company_name,omitempty"`
	// CurrentMarketCount: Number of the stock's markets that are open in the snapshots of the period's last UTC day. For the number of open markets, use this field, not `market_count`. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount int64 `json:"current_market_count"`
	// MarketCount: Number of the stock's distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount int64 `json:"market_count"`
	// SentimentScore: Sentiment implied by the prices of the stock's markets, from -1 bearish to +1 bullish. It uses order book prices where available. It is `null` when the period has no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity float64 `json:"total_liquidity"`
	// TradeCount: Number of trades in the period.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when the stock has no trades and no price signal in the period.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It is empty when the stock has no trades and no price signal in the period. Otherwise it has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueTraders: Number of distinct wallets that traded the stock's markets in the period. A wallet counts once in the whole period, not once per UTC day. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period. It is not a complete count of all traders in these markets.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// PolymarketDailyTrendItem: Polymarket activity of the stock on one UTC day.
type PolymarketDailyTrendItem struct {
	// BearishPct: Percent of the classified markets of the UTC day that are bearish. The API classifies each market as bullish, bearish or neutral from its price and from whether YES is bullish or bearish for the stock. A market without a known direction or price counts as neutral.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the classified markets of the UTC day that are bullish. The API classifies each market as bullish, bearish or neutral from its price and from whether YES is bullish or bearish for the stock. A market without a known direction or price counts as neutral.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score of the UTC day. It is `null` when the API has neither a stored score for the day nor the data to compute one.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Date: UTC day, as `YYYY-MM-DD`.
	Date string `json:"date"`
	// SentimentScore: Sentiment implied by the market prices of the UTC day, from -1 bearish to +1 bullish. It combines each price with whether YES is bullish or bearish for the stock. It comes from order book prices or, on older days, from traded prices. It is `null` without sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TradeCount: Number of trades on the UTC day.
	TradeCount int64 `json:"trade_count"`
}

// PolymarketHealthResponse: Health of the Polymarket platform.
type PolymarketHealthResponse struct {
	// Error: Error message when the platform is unhealthy.
	Error *string `json:"error,omitempty"`
	// Scheduler: Status of data collection.
	Scheduler *PolymarketSchedulerStatus `json:"scheduler,omitempty"`
	// Service: Identifier of the platform, always `polymarket-stocks`.
	Service string `json:"service"`
	// Status: `unhealthy` when the database cannot be read, otherwise `healthy`.
	Status string `json:"status"`
	// TickersTracked: Number of distinct tickers that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TickersTracked *int64 `json:"tickers_tracked,omitempty"`
	// TotalMentions: Number of mentions that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TotalMentions *int64 `json:"total_mentions,omitempty"`
	// Version: API version.
	Version string `json:"version"`
}

// PolymarketMarketSentimentDriver: One of the top 5 stocks in the Polymarket market sentiment.
type PolymarketMarketSentimentDriver struct {
	// BuzzScore: Buzz Score of the stock in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// SentimentScore: Sentiment implied by the stock's market prices in the period, from -1 bearish to +1 bullish.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Company key of the stock, such as `AAPL`.
	Ticker string `json:"ticker"`
	// TradeCount: Number of trades in the period.
	TradeCount int64 `json:"trade_count"`
}

// PolymarketMarketSentimentResponse: Polymarket market sentiment across all tracked stocks.
type PolymarketMarketSentimentResponse struct {
	// ActiveTickers: Number of distinct stocks with a trade or an open market in the period. An open market counts even without a trade or a known price direction.
	ActiveTickers int64 `json:"active_tickers"`
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BearishPct int64 `json:"bearish_pct"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BullishPct int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score of all stock trading on Polymarket in the period, measured against the platform's activity in the 90 UTC days before the period's last day. About 50 is normal, 65 is high and 80 or more is unusually high. The weights are volume 45%, breadth 25%, engagement 15% and change 15%. Change compares the period with the equally long period before it. The volume part counts trades, not trading volume. Breadth grows with the number of active tickers and markets. Engagement is liquidity per trade. When the period ends today, the rest of the day counts like that of a usual day: the median workday of the 28 days before, or on Saturday and Sunday the median weekend day. Sentiment does not change the score. For a period with volume, the baseline is a set of windows as long as the period. One window ends on each of these 90 days. Only full windows count. If the platform's data is too short for 7 full windows, the score covers the longest period with the same last day that has them, if that period and its 7 windows have volume. All other fields cover the whole period. If fewer than 7 of these windows have volume, the API instead computes the score like the Buzz Score of a stock, from the platform's totals. That score uses trades, trading volume, traders, markets, liquidity and momentum.
	BuzzScore *float64 `json:"buzz_score"`
	// CurrentMarketCount: Number of open markets in the snapshots of the period's last UTC day, summed over all stocks. For a period that ends today, it is today's count so far. When the API calculates the sum from ticker data, it can leave out stocks without trades or directional evidence. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount int64 `json:"current_market_count"`
	// Drivers: Top 5 stocks of this platform's `/trending` in the period, with the same `buzz_score`, `trade_count` and `sentiment_score`. The list is shorter when fewer stocks have activity.
	Drivers []PolymarketMarketSentimentDriver `json:"drivers,omitempty"`
	// MarketCount: Sum of the market counts of all stocks in the period. It is not a count of distinct markets across stocks. For each stock, the API counts the distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount int64 `json:"market_count"`
	// NegativeCount: Number of classified market observations that are bearish. This field is deprecated. Use `bearish_pct` with `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount int64 `json:"negative_count"`
	// NeutralCount: Number of market observations that are neutral or have no known direction. This field is deprecated. Use `bullish_pct`, `bearish_pct`, `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount int64 `json:"neutral_count"`
	// PositiveCount: Number of classified market observations that are bullish. This field is deprecated. Use `bullish_pct` with `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount int64 `json:"positive_count"`
	// SentimentScore: Weighted sentiment implied by the market prices of all stocks, from -1 bearish to +1 bullish. It uses order book prices where available. It is `0`, not `null`, when no market has directional evidence. Market prices can give directional evidence in a period without trades.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity float64 `json:"total_liquidity"`
	// TradeCount: Number of trades on all stocks in the period.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when the period has no measurable Polymarket activity.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Market Buzz Score of each UTC day, oldest first, ending with the `to` day. Each value measures its day against the 90 UTC days before that day, so it does not change with the period. It has one value per day of the period but at least 7 values; for a period without activity it can be empty. For a period shorter than 7 days, the first values cover the days before `from`. The last value covers today so far when the period ends today, and counts the rest of the day as usual.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueTraders: Number of distinct wallets that traded the markets of any stock in the period. A wallet counts once in the whole period, not once per UTC day or per stock. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// PolymarketPulseEvidence: Data-quality evidence behind the stock's Polymarket pulse.
type PolymarketPulseEvidence struct {
	// AvgSpread: Average spread of the YES token across the open markets in the latest snapshots that have a bid-ask spread.
	AvgSpread *float64 `json:"avg_spread,omitempty"`
	// DirectionalCoverage: Share of the open markets in the latest snapshots that have a directional price signal. The signal combines the price with whether YES is bullish or bearish for the stock.
	DirectionalCoverage *float64 `json:"directional_coverage,omitempty"`
	// SnapshotAt: Time of the newest stored snapshot that the pulse uses.
	SnapshotAt *string `json:"snapshot_at,omitempty"`
	// TradedMarketPct: Share of the open markets in the latest snapshots with trades on the latest UTC day.
	TradedMarketPct *float64 `json:"traded_market_pct,omitempty"`
	// ZeroTradeMarketPct: Share of the open markets in the latest snapshots without trades on the latest UTC day.
	ZeroTradeMarketPct *float64 `json:"zero_trade_market_pct,omitempty"`
}

// PolymarketRawMentionItem: One stored snapshot of a Polymarket market on the stock.
type PolymarketRawMentionItem struct {
	// Active: `true` when the market is open now. It is `false` when `market_status` is `resolved`, `expired` or `inactive`.
	Active bool `json:"active"`
	// BuyTrades: Number of Polymarket BUY trades of the market on the UTC day of the snapshot. It counts activity, not bullishness.
	BuyTrades int64 `json:"buy_trades"`
	// ConditionID: Polymarket condition ID of the market.
	ConditionID string `json:"condition_id"`
	// EndDate: End time of the market, if known. Unlike `top_mentions` of the stock detail, it keeps the full timestamp from the market catalog.
	EndDate *string `json:"end_date,omitempty"`
	// EventID: Polymarket event ID of the market.
	EventID string `json:"event_id"`
	// FetchedAt: Time when the collector fetched the snapshot. Format: date-time.
	FetchedAt string `json:"fetched_at"`
	// Liquidity: Liquidity of the market in USD at the time of the snapshot.
	Liquidity float64 `json:"liquidity"`
	// MarketSlug: Polymarket slug of the market.
	MarketSlug *string `json:"market_slug,omitempty"`
	// MarketStatus: Current status of the market. `tradable` means open and accepting orders. `open` means open, but Polymarket does not report that the market accepts orders. `resolved` means closed. `expired` means not closed but past its `end_date`. `inactive` means that Polymarket does not mark the market active. Such a market is neither closed nor expired. Values: tradable, open, resolved, inactive, expired.
	MarketStatus string `json:"market_status"`
	// MarketType: Type of the market, as the API classifies it: `up_down`, `close_above`, `hit_target`, `earnings` or `other`.
	MarketType string `json:"market_type"`
	// NoPrice: NO price in the snapshot.
	NoPrice *float64 `json:"no_price,omitempty"`
	// Question: Question or title of the market.
	Question string `json:"question"`
	// ReferencePrice: Reference price of the stock. The collector stores it with a snapshot when it needs one to classify a price-range market.
	ReferencePrice *float64 `json:"reference_price,omitempty"`
	// ReferencePriceTimestamp: Time of `reference_price`, if known.
	ReferencePriceTimestamp *string `json:"reference_price_timestamp,omitempty"`
	// SellTrades: Number of Polymarket SELL trades of the market on the UTC day of the snapshot. It counts activity, not bearishness.
	SellTrades int64 `json:"sell_trades"`
	// SentimentLabel: Label of `sentiment_score`: `positive` above 0, `negative` below 0 and `neutral` at exactly 0. Unlike the labels of the other platforms, it has no neutral band. It is `null` when `sentiment_score` is `null`.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment implied by the market's price in the snapshot, from -1 bearish to +1 bullish. It combines the price with whether YES is bullish or bearish for the stock. It uses the order book midpoint when available. Otherwise it uses the YES or NO price. It is `null` without a known direction or price evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// StrikePrice: Share price strike that the API reads from the question. It is `null` when the question names none. It is also `null` when the dollar threshold is a company value or a reported figure with a size suffix, such as `$6.00T` or `$200B`.
	StrikePrice *float64 `json:"strike_price,omitempty"`
	// TradeCount: Number of observed trades of the market on the UTC day of the snapshot.
	TradeCount int64 `json:"trade_count"`
	// UniqueTraders: Number of distinct wallets observed trading the market on the UTC day of the snapshot.
	UniqueTraders int64 `json:"unique_traders"`
	// Volume24h: Rolling 24-hour trading volume of the market in USD at the time of the snapshot.
	Volume24h float64 `json:"volume_24h"`
	// YesPrice: YES price in the snapshot.
	YesPrice *float64 `json:"yes_price,omitempty"`
}

// PolymarketRawMentionsResponse: One page of the stored Polymarket snapshots of a stock.
type PolymarketRawMentionsResponse struct {
	// Count: Number of matching snapshots before `limit` and `offset`. `results` holds only the requested page.
	Count int64 `json:"count"`
	// PeriodDays: Number of days in the period.
	PeriodDays int64 `json:"period_days"`
	// Results: Snapshots, newest first.
	Results []PolymarketRawMentionItem `json:"results"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
}

// PolymarketSchedulerStatus: Polymarket data collection status.
type PolymarketSchedulerStatus struct {
	// ErrorCount: Number of failed collection cycles since the collector started.
	ErrorCount *int64 `json:"error_count,omitempty"`
	// LastScrape: UTC time when the last collection cycle ended, in ISO 8601. It is `null` if no collection cycle has run.
	LastScrape *string `json:"last_scrape,omitempty"`
	// Note: Extra status note, such as why collection is not running.
	Note *string `json:"note,omitempty"`
	// Running: `true` while the collector marks itself as running and has sent a heartbeat within the last 90 minutes. A collector that stops cleanly makes it `false` at once.
	Running bool `json:"running"`
	// ScrapeCount: Number of collection cycles since the collector started.
	ScrapeCount *int64 `json:"scrape_count,omitempty"`
	// SuccessRate: Successful cycles divided by `scrape_count`, from 0 to 1.
	SuccessRate *float64 `json:"success_rate,omitempty"`
}

// PolymarketSearchResponse: Results of a Polymarket search.
type PolymarketSearchResponse struct {
	// Count: Number of matches before `limit`.
	Count int64 `json:"count"`
	// PeriodDays: Number of days the `summary` covers. It is always 7.
	PeriodDays int64 `json:"period_days"`
	// Query: Search query as sent.
	Query string `json:"query"`
	// Results: Matches in sort order, at most `limit`.
	Results []PolymarketSearchResultItem `json:"results"`
}

// PolymarketSearchResultItem: A stock or ETF that matches the search.
type PolymarketSearchResultItem struct {
	// Aliases: Names and listing symbols that the search matches.
	Aliases []string `json:"aliases,omitempty"`
	// Country: Country of the company. If the company has no country, it is the country of the primary listing.
	Country *string `json:"country,omitempty"`
	// Exchange: Exchange of the primary listing, such as `NYSE` or `NASDAQ`. It is `Unknown` when the exchange is not known.
	Exchange *string `json:"exchange,omitempty"`
	// Name: Company or ETF name.
	Name string `json:"name"`
	// Sector: Sector of the company. It is `null` when the match is an ETF.
	Sector *string `json:"sector,omitempty"`
	// Summary: Polymarket activity of the last 7 UTC days.
	Summary PolymarketSearchSummary `json:"summary"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// Type: Asset type, such as `Stock` or `ETF`. It defaults to `Stock`.
	Type *string `json:"type,omitempty"`
}

// PolymarketSearchSummary: Polymarket activity of a match in the last 7 UTC days.
type PolymarketSearchSummary struct {
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// SentimentScore: Sentiment implied by the prices of the stock's markets, from -1 bearish to +1 bullish. It uses order book prices where available. It is `null` when the last 7 UTC days have no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TradeCount: Number of trades in the last 7 UTC days.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
}

// PolymarketStatsResponse: Size of the Polymarket dataset.
type PolymarketStatsResponse struct {
	// OpenMarketsCurrent: Number of Polymarket markets that are open now. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	OpenMarketsCurrent *int64 `json:"open_markets_current,omitempty"`
	// OpenTickersCurrent: Number of distinct tickers with at least one Polymarket market that is open now.
	OpenTickersCurrent *int64 `json:"open_tickers_current,omitempty"`
	// SupportedTickers: Number of company and ETF keys that Polymarket Stocks supports.
	SupportedTickers int64 `json:"supported_tickers"`
	// TotalMarkets: Number of distinct Polymarket markets, by `condition_id`.
	TotalMarkets int64 `json:"total_markets"`
	// TotalTrades: Number of Polymarket trades over all stored UTC days.
	TotalTrades int64 `json:"total_trades"`
	// TradedMarketsToday: Number of distinct Polymarket markets with trades on the current UTC day.
	TradedMarketsToday *int64 `json:"traded_markets_today,omitempty"`
	// TradedTickersToday: Number of distinct tickers with Polymarket trades on the current UTC day. A ticker with only sentiment data today does not count.
	TradedTickersToday *int64 `json:"traded_tickers_today,omitempty"`
	// TradesToday: Number of Polymarket trades on the current UTC day.
	TradesToday *int64 `json:"trades_today,omitempty"`
	// UniqueTickers: Number of distinct tickers with stored Polymarket markets.
	UniqueTickers int64 `json:"unique_tickers"`
}

// PolymarketStockDetailResponse: Polymarket data of one stock or ETF in the period.
type PolymarketStockDetailResponse struct {
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// CurrentMarketCount: Number of the stock's markets that are open in the snapshots of the period's last UTC day. For the number of open markets, use this field, not `market_count`. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount *int64 `json:"current_market_count,omitempty"`
	// DailyTrend: Activity of the stock on each UTC day with data in the period, newest first.
	DailyTrend []PolymarketDailyTrendItem `json:"daily_trend,omitempty"`
	// Found: `true` when this platform has data for the asset in the period. It is `false` when the asset is supported but has no data in the period. For an unsupported asset, the API returns `404` with the error code `unsupported_ticker`. This field is deprecated. The v2 API drops it. Use `buzz_score` instead, which is `null` when the asset has no data in the period.
	// Deprecated: Retained for API compatibility.
	Found bool `json:"found"`
	// MarketCount: Number of the stock's distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount *int64 `json:"market_count,omitempty"`
	// NegativeCount: Number of classified market observations that are bearish. This field is deprecated. Use `bearish_pct` with `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount *int64 `json:"negative_count,omitempty"`
	// NeutralCount: Number of market observations that are neutral or have no known direction. This field is deprecated. Use `bullish_pct`, `bearish_pct`, `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount *int64 `json:"neutral_count,omitempty"`
	// PeriodDays: Number of days in the period.
	PeriodDays *int64 `json:"period_days,omitempty"`
	// PositiveCount: Number of classified market observations that are bullish. This field is deprecated. Use `bullish_pct` with `trade_count` and `market_count` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount *int64 `json:"positive_count,omitempty"`
	// Pulse: Current interpretation of the stock's Polymarket data, built from the latest stored snapshots. It does not repeat the top-level fields. The evidence of single markets stays in `top_mentions`. It is `null` only when `found` is `false`.
	Pulse *PolymarketTickerPulse `json:"pulse,omitempty"`
	// SentimentScore: Sentiment implied by the prices of the stock's markets, from -1 bearish to +1 bullish. It uses order book prices where available. It is `null` when the period has no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// TopMentions: Top markets of the stock that Polymarket marked active and not closed in at least one snapshot of the period. Today counts with its data so far when the period ends today. The list has at most 10 markets. Directional markets come first. A market is directional when the API knows whether YES is bullish or bearish for the stock. When the period has both bullish and bearish markets, the list keeps at least one of each. The API then ranks by trade count. Markets that are not open rank lower. The 24-hour volume and liquidity break ties. For a completed day, the API uses the top markets it stored for that day. They stay after the API deletes the day's snapshots. For days without them, the API uses the stored snapshots. When a market appears in both, the API uses the snapshot. Prices and liquidity of an item come from its snapshot from the period. They can differ from the current market state. `active` shows whether the market is open now. `market_status` gives its current state. Both come from current market metadata when it exists. So a market from earlier in the period can now have a state that is not open. The ranking uses the stored state, so it can differ from `market_status`.
	TopMentions []PolymarketTopMention `json:"top_mentions,omitempty"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity *float64 `json:"total_liquidity,omitempty"`
	// TradeCount: Number of trades in the period.
	TradeCount *int64 `json:"trade_count,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// Type: Type of the asset the key names: `stock` for a company or `etf` for an ETF. The `type` filter of `/trending` uses these values too. Every response of this endpoint has this field. The key itself never shows the type. Values: stock, etf.
	Type string `json:"type"`
	// UniqueTraders: Number of distinct wallets that traded the stock's markets in the period. A wallet counts once in the whole period, not once per UTC day. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period. It is not a complete count of all traders in these markets.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// PolymarketTickerPulse: Interpretation of the stock's current Polymarket data.
type PolymarketTickerPulse struct {
	// Confidence: Confidence of the interpretation. Coverage, trade breadth, spread, liquidity and recency each set an upper limit for it.
	Confidence float64 `json:"confidence"`
	// Evidence: Quality summary of the data behind the interpretation. It does not repeat other fields.
	Evidence PolymarketPulseEvidence `json:"evidence"`
	// Mood: Current interpretation of the stock's Polymarket data. The first rule that applies sets it. Without snapshots, it is `unclear`. Without a directional signal, it is `illiquid` under USD 1,000 of liquidity and `event_driven` with an earnings market. With directional signals on under a quarter of the open markets, it is `unclear`. It is `mixed` when the markets give opposing directional signals, one above +0.05 and one below -0.05. A near-zero aggregate sentiment alone does not make it `mixed`. It is `bullish` at a weighted sentiment of +0.08 or more and `bearish` at -0.08 or less. It is `illiquid` when at least 90% of the markets have no trades and liquidity is under USD 5,000. Otherwise it is `unclear`. Values: bullish, bearish, mixed, event_driven, illiquid, unclear.
	Mood string `json:"mood"`
	// ThinData: `true` when fewer than 2 markets are open, under a quarter of them have a directional signal, no market has trades or order book depth or the snapshots are stale. Snapshots are stale when more than half of the markets have none from the last 90 minutes.
	ThinData bool `json:"thin_data"`
	// Warnings: Warnings about data quality, freshness and tradability, such as `thin_data`, `stale_snapshot`, `low_directional_coverage`, `high_average_spread`, `low_trade_breadth`, `no_recent_trades`, `low_liquidity` or `low_participant_evidence`. The codes are stable and machine-readable.
	Warnings []string `json:"warnings,omitempty"`
	// Why: One to four reason codes behind the interpretation, such as `opposing_market_signals`, `bullish_price_signal`, `thin_data` or `orderbook_signal_without_recent_trades`. The codes are stable and machine-readable.
	Why []string `json:"why"`
}

// PolymarketTopMention: One of the stock's top Polymarket markets, with its current open or closed state.
type PolymarketTopMention struct {
	// Active: `true` when the market is open now. It comes from current market metadata. Without current metadata for the market, it shows the state from the item's snapshot.
	Active bool `json:"active"`
	// BuzzScore: Buzz Score of this market alone, from the activity in its snapshot from the period.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// ConditionID: Polymarket condition ID of the market.
	ConditionID string `json:"condition_id"`
	// EndDate: End date of the market, as `YYYY-MM-DD`.
	EndDate *string `json:"end_date,omitempty"`
	// Liquidity: Liquidity of the market in USD in its snapshot from the period. It can differ from the live value.
	Liquidity float64 `json:"liquidity"`
	// MarketStatus: Current status of the market. `tradable` means open and accepting orders. `open` means open, but Polymarket does not report that the market accepts orders. `resolved` means closed. `expired` means not closed but past its `end_date`. `inactive` means that Polymarket does not mark the market active. Such a market is neither closed nor expired. It comes from current market metadata. Without current metadata for the market, it shows the state from the item's snapshot. Values: tradable, open, resolved, inactive, expired.
	MarketStatus string `json:"market_status"`
	// MarketType: Type of the market, as the API classifies it: `up_down`, `close_above`, `hit_target`, `earnings` or `other`.
	MarketType string `json:"market_type"`
	// NoPrice: NO price in the market's snapshot from the period. It can differ from the live price.
	NoPrice *float64 `json:"no_price,omitempty"`
	// Question: Question or title of the market.
	Question string `json:"question"`
	// SentimentScore: Sentiment implied by the market's price in its snapshot from the period, from -1 bearish to +1 bullish. It combines the price with whether YES is bullish or bearish for the stock. It uses the order book midpoint when available. Otherwise it uses the YES or NO price. It is a neutral `0.0` when the direction is not classified.
	SentimentScore float64 `json:"sentiment_score"`
	// TradeCount: Number of trades of the market on the UTC day of its snapshot from the period.
	TradeCount *int64 `json:"trade_count,omitempty"`
	// Volume24h: Rolling 24-hour trading volume of the market in USD in its snapshot from the period. It can differ from the live value.
	Volume24h float64 `json:"volume_24h"`
	// YesPrice: YES price in the market's snapshot from the period. It can differ from the live price.
	YesPrice *float64 `json:"yes_price,omitempty"`
}

// PolymarketTrendingCountry: A country in the Polymarket trending list.
type PolymarketTrendingCountry struct {
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. Exact half percentage points round to the nearest even integer.
	BearishPct int64 `json:"bearish_pct"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. Exact half percentage points round to the nearest even integer.
	BullishPct int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. It uses the trades, volume, traders, markets, liquidity and momentum of the sector's or country's tickers.
	BuzzScore *float64 `json:"buzz_score"`
	// Country: Name of the country. Each ticker counts in the country of its company. If the company has no country, the ticker counts in the country of its primary listing.
	Country string `json:"country"`
	// CurrentMarketCount: Number of open markets in the snapshots of the period's last UTC day, summed over the sector's or country's stocks. For the number of open markets, use this field, not `market_count`. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount int64 `json:"current_market_count"`
	// MarketCount: Sum of the market counts of the sector's or country's tickers in the period. It is not a count of distinct markets across tickers. For each ticker, the API counts the distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount int64 `json:"market_count"`
	// SentimentScore: Weighted sentiment implied by the market prices of the sector's or country's tickers, from -1 bearish to +1 bullish. It uses order book prices where available. A ticker without trades still adds its price signal. It is `null` when the period has no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TopTickers: Top 5 tickers by `trade_count`.
	TopTickers []string `json:"top_tickers"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity float64 `json:"total_liquidity"`
	// TradeCount: Number of trades on the sector's or country's tickers in the period.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct tickers of the sector or country with Polymarket data in the period.
	UniqueTickers int64 `json:"unique_tickers"`
	// UniqueTraders: Number of distinct wallets that traded the markets of the sector's or country's tickers in the period. A wallet counts once in the whole period, not once per UTC day or per ticker. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// PolymarketTrendingSector: A sector in the Polymarket trending list.
type PolymarketTrendingSector struct {
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. Exact half percentage points round to the nearest even integer.
	BearishPct int64 `json:"bearish_pct"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral. Exact half percentage points round to the nearest even integer.
	BullishPct int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. It uses the trades, volume, traders, markets, liquidity and momentum of the sector's or country's tickers.
	BuzzScore *float64 `json:"buzz_score"`
	// CurrentMarketCount: Number of open markets in the snapshots of the period's last UTC day, summed over the sector's or country's stocks. For the number of open markets, use this field, not `market_count`. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount int64 `json:"current_market_count"`
	// MarketCount: Sum of the market counts of the sector's or country's tickers in the period. It is not a count of distinct markets across tickers. For each ticker, the API counts the distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount int64 `json:"market_count"`
	// Sector: Name of the sector.
	Sector string `json:"sector"`
	// SentimentScore: Weighted sentiment implied by the market prices of the sector's or country's tickers, from -1 bearish to +1 bullish. It uses order book prices where available. A ticker without trades still adds its price signal. It is `null` when the period has no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TopTickers: Top 5 tickers by `trade_count`.
	TopTickers []string `json:"top_tickers"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity float64 `json:"total_liquidity"`
	// TradeCount: Number of trades on the sector's or country's tickers in the period.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct tickers of the sector or country with Polymarket data in the period.
	UniqueTickers int64 `json:"unique_tickers"`
	// UniqueTraders: Number of distinct wallets that traded the markets of the sector's or country's tickers in the period. A wallet counts once in the whole period, not once per UTC day or per ticker. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// PolymarketTrendingStock: A stock or ETF in the Polymarket trending list, in a format compatible with Reddit and X/Twitter.
type PolymarketTrendingStock struct {
	// BearishPct: Percent of the classified market observations that are bearish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BearishPct int64 `json:"bearish_pct"`
	// BullishPct: Percent of the classified market observations that are bullish. Each market counts once for every UTC day it is observed, so one market can count on several days. The API classifies each observation as bullish, bearish or neutral from the market price and from whether YES is bullish or bearish for the stock. An observation without a known direction or price counts as neutral.
	BullishPct int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// CurrentMarketCount: Number of the stock's markets that are open in the snapshots of the period's last UTC day. For the number of open markets, use this field, not `market_count`. A market is open when Polymarket marks it active and not closed and its `end_date` has not passed.
	CurrentMarketCount int64 `json:"current_market_count"`
	// MarketCount: Number of the stock's distinct markets whose lifetime overlaps the period. The lifetime of a market comes from the API's market catalog. It starts at the market's first listing or its start date, whichever is earlier. A closed market ends at its closing time. Without a closing time, it ends at its scheduled end. Any other market ends at its scheduled end or its last listing, whichever is later. An active market without a scheduled end lasts until now.
	MarketCount int64 `json:"market_count"`
	// SentimentScore: Sentiment implied by the prices of the stock's markets, from -1 bearish to +1 bullish. It uses order book prices where available. It is `null` when the period has no directional sentiment evidence.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Company or ETF key, such as `AAPL` or `EWG`.
	Ticker string `json:"ticker"`
	// TotalLiquidity: Sum of the daily liquidity balances in USD over the period, not a current snapshot. See Buzz Score in the API description.
	TotalLiquidity float64 `json:"total_liquidity"`
	// TradeCount: Number of trades in the period.
	TradeCount int64 `json:"trade_count"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueTraders: Number of distinct wallets that traded the stock's markets in the period. A wallet counts once in the whole period, not once per UTC day. The count includes the proxy wallet of each observed trade and each maker wallet that a trade names. Until yesterday's daily update finishes, the count uses yesterday's trades for stocks without a daily total. It is `null` when the stored wallet-level trades do not cover the whole period. It is not a complete count of all traders in these markets.
	UniqueTraders *int64 `json:"unique_traders,omitempty"`
}

// ProfessionalAccountRequiredError: Error `403` for a Professional endpoint called with a Free, Plus or Hobby key.
type ProfessionalAccountRequiredError struct {
	// Detail: Error details.
	Detail ProfessionalAccountRequiredErrorDetail `json:"detail"`
}

// ProfessionalAccountRequiredErrorDetail: Details of a request to an endpoint the plan does not include.
type ProfessionalAccountRequiredErrorDetail struct {
	// AccountType: Plan of the API key: `free`, `plus` or `hobby`.
	AccountType string `json:"account_type"`
	// Error: Short name of the error.
	Error string `json:"error"`
	// Message: Error message with the upgrade link.
	Message string `json:"message"`
}

// RateLimitError: Error `429` for an exceeded per-minute rate limit or monthly quota.
type RateLimitError struct {
	// Detail: Error details.
	Detail RateLimitErrorDetail `json:"detail"`
}

// RateLimitErrorDetail: Details of an exceeded per-minute rate limit or monthly quota.
type RateLimitErrorDetail struct {
	// AccountType: Plan of the API key. A key without a known plan gets the limits of the Free plan.
	AccountType string `json:"account_type"`
	// Contact: URL of the pricing or support page.
	Contact *string `json:"contact,omitempty"`
	// Error: Short name of the error.
	Error string `json:"error"`
	// Limit: Request limit of the current window.
	Limit *int64 `json:"limit,omitempty"`
	// Message: Error message.
	Message string `json:"message"`
	// Remaining: Requests left in the current window.
	Remaining *int64 `json:"remaining,omitempty"`
	// ResetAt: UTC time when the current window resets.
	ResetAt *string `json:"reset_at,omitempty"`
	// Used: Requests made in the current window, if known.
	Used *int64 `json:"used,omitempty"`
}

// RedditMarketSentimentDriver: One of the top 5 stocks in the Reddit market sentiment.
type RedditMarketSentimentDriver struct {
	// BuzzScore: Buzz Score of the stock in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the stock's rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Ticker of the stock.
	Ticker string `json:"ticker"`
}

// RedditMarketSentimentResponse: Reddit market sentiment across all tracked stocks.
type RedditMarketSentimentResponse struct {
	// ActiveTickers: Number of distinct stock tickers with at least one mention across the whole period.
	ActiveTickers int64 `json:"active_tickers"`
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score of all stock discussion on Reddit in the period, measured against the platform's activity in the 90 UTC days before the period's last day. About 50 is normal, 65 is high and 80 or more is unusually high. The weights are volume 45%, breadth 25%, engagement 15% and change 15%. Change compares the period with the equally long period before it. The volume part counts weighted mentions. Breadth grows with the number of active tickers and the subreddit spread. Engagement is upvotes per weighted mention. When the period ends today, the rest of the day counts like that of a usual day: the median workday of the 28 days before, or on Saturday and Sunday the median weekend day. Sentiment does not change the score. For a period with volume, the baseline is a set of windows as long as the period. One window ends on each of these 90 days. Only full windows count. If the platform's data is too short for 7 full windows, the score covers the longest period with the same last day that has them, if that period and its 7 windows have volume. All other fields cover the whole period. If fewer than 7 of these windows have volume, the API instead computes the score like the Buzz Score of a stock, from the platform's totals. That score includes the subreddit spread.
	BuzzScore *float64 `json:"buzz_score"`
	// Drivers: Top 5 stocks of this platform's `/trending` in the period, with the same `buzz_score`, `mentions` and `sentiment_score`. The list is shorter when fewer stocks have activity.
	Drivers []RedditMarketSentimentDriver `json:"drivers,omitempty"`
	// Mentions: Number of Reddit mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount int64 `json:"negative_count"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount int64 `json:"neutral_count"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount int64 `json:"positive_count"`
	// SentimentScore: Average sentiment score of all rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions in the period, upvotes minus downvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Market Buzz Score of each UTC day, oldest first, ending with the `to` day. Each value measures its day against the 90 UTC days before that day, so it does not change with the period. It has one value per day of the period but at least 7 values; for a period without activity it can be empty. For a period shorter than 7 days, the first values cover the days before `from`. The last value covers today so far when the period ends today, and counts the rest of the day as usual.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct Reddit posts in the period. A post and its comments count once in the whole period, not once per UTC day.
	UniquePosts int64 `json:"unique_posts"`
}

// RedditRawMentionItem: One Reddit mention of the stock.
type RedditRawMentionItem struct {
	// Author: Public Reddit user name, if collected. Treat it as personal data.
	Author *string `json:"author,omitempty"`
	// CommentID: ID of the Reddit comment. It is `null` when the mention comes from the post itself.
	CommentID *string `json:"comment_id,omitempty"`
	// CreatedUTC: UTC time when the post or comment was written. It ends in `Z`. Format: date-time.
	CreatedUTC string `json:"created_utc"`
	// IsInherited: `true` when the mention is an inherited thread-context mention. Its ticker then comes from the post or comment it replies to, not from its own text.
	IsInherited bool `json:"is_inherited"`
	// PostID: ID of the Reddit post.
	PostID *string `json:"post_id,omitempty"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit *string `json:"subreddit,omitempty"`
	// TextSnippet: Stored snippet of the mention. The collector removes URLs, link targets, Markdown images and bare domains before detection and storage. Link labels and code spans stay. Mentions stored before a cleanup change keep their older text.
	TextSnippet string `json:"text_snippet"`
	// Upvotes: Reddit score of the post or comment, upvotes minus downvotes.
	Upvotes int64 `json:"upvotes"`
}

// RedditRawMentionsResponse: One page of Reddit mentions of one stock.
type RedditRawMentionsResponse struct {
	// Count: Number of matching mentions before `limit` and `offset`. It follows the `include_inherited` filter. `results` holds only the requested page.
	Count int64 `json:"count"`
	// PeriodDays: Number of days in the period.
	PeriodDays int64 `json:"period_days"`
	// Results: Mentions, newest first.
	Results []RedditRawMentionItem `json:"results"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
}

// RedditStatsResponse: Size of the Reddit Stocks dataset.
type RedditStatsResponse struct {
	// MentionsToday: Number of mentions written since 00:00 UTC today. Posts, comments and inherited thread-context mentions all count.
	MentionsToday *int64 `json:"mentions_today,omitempty"`
	// SupportedTickers: Number of tickers that Reddit Stocks supports.
	SupportedTickers int64 `json:"supported_tickers"`
	// TotalMentions: Number of Reddit stock mentions, all time.
	TotalMentions int64 `json:"total_mentions"`
	// UniqueTickers: Number of distinct tickers with stored mentions.
	UniqueTickers int64 `json:"unique_tickers"`
	// UniqueTickersToday: Number of distinct tickers with mentions written since 00:00 UTC today. Posts, comments and inherited thread-context mentions all count. Ticker symbols match only in upper case. Company names and aliases match in any case.
	UniqueTickersToday *int64 `json:"unique_tickers_today,omitempty"`
}

// RedditSubredditTickerDay: Mentions of one asset in one subreddit on one UTC day.
type RedditSubredditTickerDay struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// Date: UTC day, as `YYYY-MM-DD`. Format: date.
	Date string `json:"date"`
	// ExplicitMentions: Number of mentions that name the asset in the text of the post or comment.
	ExplicitMentions int64 `json:"explicit_mentions"`
	// InheritedMentions: Number of inherited thread-context mentions. These are replies that name no asset themselves. Their direct parent names only this asset.
	InheritedMentions int64 `json:"inherited_mentions"`
	// Mentions: Number of mentions. It is `explicit_mentions` plus `inherited_mentions`.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Lowercase subreddit name without `r/`.
	Subreddit string `json:"subreddit"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TotalUpvotes: Sum of the Reddit scores of these mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// UniquePosts: Number of distinct posts with these mentions. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// RootHealthResponse: Health of the API and of every platform.
type RootHealthResponse struct {
	// Service: Name of the service, always `adanos-api`.
	Service *string `json:"service,omitempty"`
	// Services: The `/health` response of each platform, keyed by platform name, such as `reddit-stocks`. A platform that does not answer within 5 seconds has the `status` `timeout` instead. A check that fails with an error gives the `status` `unhealthy` and an `error`.
	Services map[string]map[string]json.RawMessage `json:"services"`
	// Status: `healthy` when every platform check passed, otherwise `unhealthy`. Values: healthy, unhealthy.
	Status string `json:"status"`
	// Summary: Counts of the platform checks.
	Summary RootHealthSummary `json:"summary"`
	// Version: API version.
	Version string `json:"version"`
}

// RootHealthSummary: Counts of the platform health checks.
type RootHealthSummary struct {
	// Healthy: Number of platform checks that passed.
	Healthy int64 `json:"healthy"`
	// Total: Number of platform checks.
	Total int64 `json:"total"`
	// Unhealthy: Number of platform checks that failed.
	Unhealthy int64 `json:"unhealthy"`
	// UnhealthyServices: Platforms whose check failed, such as `reddit-stocks`.
	UnhealthyServices []string `json:"unhealthy_services"`
}

// SchedulerStatus: Status of data collection.
type SchedulerStatus struct {
	// ErrorCount: Number of failed collection cycles.
	ErrorCount *int64 `json:"error_count,omitempty"`
	// LastScrape: UTC time when the last collection cycle ended, in ISO 8601. It is `null` if no collection cycle has run.
	LastScrape *string `json:"last_scrape,omitempty"`
	// Note: Extra status note, such as why collection is not running.
	Note *string `json:"note,omitempty"`
	// Running: `true` while the collector marks itself as running and has sent a heartbeat within the last 90 minutes. A collector that stops cleanly makes it `false` at once.
	Running bool `json:"running"`
	// ScrapeCount: Number of collection cycles.
	ScrapeCount *int64 `json:"scrape_count,omitempty"`
	// SuccessRate: Successful cycles divided by `scrape_count`, from 0 to 1.
	SuccessRate *float64 `json:"success_rate,omitempty"`
}

// SearchResponse: Stocks and ETFs that match a search.
type SearchResponse struct {
	// Count: Number of matches before `limit`.
	Count int64 `json:"count"`
	// PeriodDays: Number of days the `summary` covers. It is always 7.
	PeriodDays int64 `json:"period_days"`
	// Query: Search query as sent.
	Query string `json:"query"`
	// Results: Matches in sort order, at most `limit`.
	Results []SearchResultItem `json:"results"`
}

// SearchResultItem: A stock or ETF that matches the search.
type SearchResultItem struct {
	// Aliases: Other names the search matches.
	Aliases []string `json:"aliases,omitempty"`
	// Country: Country of the company's headquarters.
	Country *string `json:"country,omitempty"`
	// Exchange: Exchange of the listing, such as `NYSE` or `NASDAQ`. It is `Unknown` when the exchange is not known.
	Exchange *string `json:"exchange,omitempty"`
	// Name: Company or ETF name.
	Name string `json:"name"`
	// Sector: Sector of the company.
	Sector *string `json:"sector,omitempty"`
	// Summary: Reddit activity of the last 7 UTC days.
	Summary StockSearchSummary `json:"summary"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// Type: Asset type, such as `Stock` or `ETF`. It defaults to `Stock`.
	Type *string `json:"type,omitempty"`
}

// SentimentAnalyzeRequest: A text to score, with an optional target company.
type SentimentAnalyzeRequest struct {
	// Target: Company to score the text for, as a name or ticker, such as `Apple` or `AAPL`. Name a company that appears in the text. The API does not check this. A company name works best. "Goldman Sachs cuts Apple price target" is negative for `Apple` and neutral for `Goldman Sachs`.
	Target *string `json:"target,omitempty"`
	// Text: Financial text to score, such as a news headline or a sentence about a company.
	Text string `json:"text"`
}

// SentimentAnalyzeResponse: The sentiment of one text.
type SentimentAnalyzeResponse struct {
	// Components: Parts of the engine's score.
	Components SentimentComponents `json:"components"`
	// SentimentLabel: Sentiment label. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. Values: positive, neutral, negative.
	SentimentLabel string `json:"sentiment_label"`
	// SentimentScore: Sentiment score of the text, from -1 bearish to +1 bullish.
	SentimentScore float64 `json:"sentiment_score"`
	// Text: The scored text, with leading and trailing whitespace removed.
	Text string `json:"text"`
}

// SentimentComponents: Parts of the engine's score that the API publishes.
type SentimentComponents struct {
	// ContextualFinanceMatches: Contextual finance phrases that the engine used for the score. Only engine 5.4.1 sets it. Since engine 5.5, it is empty. This field is deprecated.
	// Deprecated: Retained for API compatibility.
	ContextualFinanceMatches []string `json:"contextual_finance_matches,omitempty"`
	// EmojiScore: Sentiment score from emojis. Only engine 5.4.1 sets it. Since engine 5.5, it is `0`. This field is deprecated.
	// Deprecated: Retained for API compatibility.
	EmojiScore float64 `json:"emoji_score"`
	// EngineVersion: Version of the sentiment engine.
	EngineVersion string `json:"engine_version"`
	// ModelScore: Raw model score from -1 to +1. It is the probability of positive minus the probability of negative. `sentiment_score` is this value mapped onto the scale of all platforms, where +0.14 and -0.14 separate positive and negative from neutral.
	ModelScore *float64 `json:"model_score,omitempty"`
	// PhraseAdjustment: Adjustment from directional finance phrases. Only engine 5.4.1 sets it. Since engine 5.5, it is `0`. This field is deprecated.
	// Deprecated: Retained for API compatibility.
	PhraseAdjustment float64 `json:"phrase_adjustment"`
	// PhraseMatches: Directional finance phrases the engine matched. Only engine 5.4.1 sets it. Since engine 5.5, it is empty. This field is deprecated.
	// Deprecated: Retained for API compatibility.
	PhraseMatches []SentimentPhraseMatch `json:"phrase_matches,omitempty"`
	// RobertaScore: RoBERTa ensemble score. Only engine 5.4.1 sets it. Since engine 5.5, it is `null`. This field is deprecated. Use `model_score` instead.
	// Deprecated: Retained for API compatibility.
	RobertaScore *float64 `json:"roberta_score,omitempty"`
	// VaderCompound: VADER compound score after finance lexicon tuning. Only engine 5.4.1 sets it. Since engine 5.5, it is `null`. This field is deprecated.
	// Deprecated: Retained for API compatibility.
	VaderCompound *float64 `json:"vader_compound,omitempty"`
}

// SentimentPhraseMatch: A directional finance phrase the engine matched.
type SentimentPhraseMatch struct {
	// Phrase: Matched finance phrase.
	Phrase string `json:"phrase"`
	// Score: Internal sentiment score of the phrase.
	Score float64 `json:"score"`
}

// StockExplanationResponse: AI explanation of why a stock is trending.
type StockExplanationResponse struct {
	// Cached: `true` when the explanation comes from the cache. The cache keeps an explanation for 6 hours. If the model is rate limited or times out, the API returns an older stored explanation if one exists. That explanation has `cached: true` and its original `generated_at`.
	Cached bool `json:"cached"`
	// CompanyName: Name of the company or ETF.
	CompanyName *string `json:"company_name,omitempty"`
	// Explanation: One or two sentences on why the stock is trending, written from dated evidence about this stock. Without strong evidence, it says there is no clear catalyst.
	Explanation string `json:"explanation"`
	// GeneratedAt: UTC time when the explanation was written.
	GeneratedAt string `json:"generated_at"`
	// Model: Language model that wrote the explanation. The default is `deepseek-ai/DeepSeek-V4.1-Flash-1017`. An ETF gets a fixed sentence without a model call. `model` is then `etf-fallback` and `cached` is `false`.
	Model *string `json:"model,omitempty"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
}

// StockSearchSummary: Reddit activity of a search match in the last 7 UTC days.
type StockSearchSummary struct {
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the last 7 UTC days, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` without mentions in the last 7 UTC days.
	Trend *string `json:"trend,omitempty"`
}

// StockSentiment: Reddit activity and sentiment of one stock or ETF in the period.
type StockSentiment struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The value is the same on `/trending`, `/stock/{ticker}`, `/compare` and `/search` for the same ticker and period.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// DailyTrend: Mentions, sentiment and Buzz Score of each UTC day in the period, newest first. A day without mentions has no entry. Inherited thread-context mentions count too. A mention counts on the UTC day it was written, even when the API stores it later, as long as `/mentions` still covers that day.
	DailyTrend []DailyTrendItem `json:"daily_trend,omitempty"`
	// Found: `true` when this platform has data for the asset in the period. It is `false` when the asset is supported but has no data in the period. For an unsupported asset, the API returns `404` with the error code `unsupported_ticker`. This field is deprecated. The v2 API drops it. Use `buzz_score` instead, which is `null` when the asset has no data in the period.
	// Deprecated: Retained for API compatibility.
	Found bool `json:"found"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions *int64 `json:"mentions,omitempty"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount *int64 `json:"negative_count,omitempty"`
	// NeutralCount: Number of mentions labeled `neutral`. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount *int64 `json:"neutral_count,omitempty"`
	// PeriodDays: Number of days in the period.
	PeriodDays *int64 `json:"period_days,omitempty"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount *int64 `json:"positive_count,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount *int64 `json:"subreddit_count,omitempty"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TopMentions: Top 10 explicit mentions in the period, ranked by upvotes, then recency. Inherited thread-context mentions are left out.
	TopMentions []TopMention `json:"top_mentions,omitempty"`
	// TopSubreddits: Top 5 subreddits by mentions across the period, inherited thread-context mentions included. Each day counts the same mentions as the total. Ties are alphabetical. Mentions without a subreddit count under `unknown`, together with mentions in r/unknown. If only counts are available for part of a subreddit's history, its scores are `null`.
	TopSubreddits []SubredditCount `json:"top_subreddits,omitempty"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// UniquePosts: Number of distinct posts. A post and its comments count once.
	UniquePosts *int64 `json:"unique_posts,omitempty"`
}

// SubredditCount: Activity of the stock in one subreddit.
type SubredditCount struct {
	// BuzzScore: Buzz Score of the stock in this subreddit in the period. It uses only mentions and engagement, not the other parts of the Buzz Score.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Count: Deprecated copy of `mentions`. Use `mentions` instead.
	// Deprecated: Retained for API compatibility.
	Count int64 `json:"count"`
	// Mentions: Number of mentions of the stock in this subreddit.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the stock's rated mentions in this subreddit in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit string `json:"subreddit"`
}

// TopMention: One of the most upvoted mentions of the stock.
type TopMention struct {
	// CreatedUTC: UTC time when the post or comment was written. Format: date-time.
	CreatedUTC string `json:"created_utc"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel string `json:"sentiment_label"`
	// SentimentScore: Sentiment score of the mention, from -1 bearish to +1 bullish.
	SentimentScore float64 `json:"sentiment_score"`
	// Subreddit: Subreddit name without `r/`.
	Subreddit string `json:"subreddit"`
	// TextSnippet: Cleaned paragraph of the post or comment around the detected ticker, at most 500 characters long.
	TextSnippet string `json:"text_snippet"`
	// Upvotes: Reddit score of the post or comment, upvotes minus downvotes.
	Upvotes int64 `json:"upvotes"`
}

// TrendingCountry: A country in the Reddit trending list.
type TrendingCountry struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions per UTC day of the sector's or country's tickers.
	BuzzScore float64 `json:"buzz_score"`
	// Country: Name of the country.
	Country string `json:"country"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of all rated mentions of the tickers, from -1 bearish to +1 bullish. A ticker with more rated mentions weighs more. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct stock tickers with at least one mention in this group across the whole period.
	UniqueTickers int64 `json:"unique_tickers"`
}

// TrendingSector: A sector in the Reddit trending list.
type TrendingSector struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions per UTC day of the sector's or country's tickers.
	BuzzScore float64 `json:"buzz_score"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included.
	Mentions int64 `json:"mentions"`
	// Sector: Name of the sector.
	Sector string `json:"sector"`
	// SentimentScore: Average sentiment score of all rated mentions of the tickers, from -1 bearish to +1 bullish. A ticker with more rated mentions weighs more. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueTickers: Number of distinct stock tickers with at least one mention in this group across the whole period.
	UniqueTickers int64 `json:"unique_tickers"`
}

// TrendingStock: A stock or ETF in the Reddit trending list.
type TrendingStock struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The value is the same on `/trending`, `/stock/{ticker}`, `/compare` and `/search` for the same ticker and period.
	BuzzScore float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of mentions in the period, inherited thread-context mentions included. A post or comment that names 50 to 99 distinct tickers adds a mention of each with a sentiment score of `0.0`. The API skips a post or comment that names 100 or more.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Mentions from a post or comment with 50 to 99 distinct tickers count as `0.0`. So do mentions from German-language subreddits such as `r/mauerstrassenwetten`.
	SentimentScore *float64 `json:"sentiment_score"`
	// SubredditCount: Number of distinct subreddits with mentions in the period. Each subreddit counts once across all days.
	SubredditCount int64 `json:"subreddit_count"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TotalUpvotes: Sum of the Reddit scores of the mentions, upvotes minus downvotes. It is negative when downvotes outnumber upvotes.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniquePosts: Number of distinct posts. A post and its comments count once.
	UniquePosts int64 `json:"unique_posts"`
}

// UnsupportedAssetError: Error `404` for an unsupported asset.
type UnsupportedAssetError struct {
	// Detail: Error details.
	Detail UnsupportedAssetErrorDetail `json:"detail"`
}

// UnsupportedAssetErrorDetail: Details of a request for an unsupported asset.
type UnsupportedAssetErrorDetail struct {
	// ErrorCode: Error code. It is `unsupported_symbol` on Reddit Crypto and `unsupported_ticker` on the other platforms.
	ErrorCode string `json:"error_code"`
	// Message: Error message.
	Message string `json:"message"`
}

// ValidationError: One invalid input.
type ValidationError struct {
	// Loc: Location of the invalid input, such as `["query", "limit"]`.
	Loc []json.RawMessage `json:"loc"`
	// Msg: Error message.
	Msg string `json:"msg"`
	// Type: Error type, such as `less_than_equal`.
	Type string `json:"type"`
}

// XCompareResponse: A comparison of several stocks and ETFs on X/Twitter.
type XCompareResponse struct {
	// PeriodDays: Number of days in the period, `from` and `to` included. Without `from`, the period has 7 days.
	PeriodDays int64 `json:"period_days"`
	// Stocks: Stocks and ETFs, highest `buzz_score` first. The API sorts ties by ticker in ascending order.
	Stocks []XCompareStockItem `json:"stocks"`
}

// XCompareStockItem: A stock or ETF in an X/Twitter comparison.
type XCompareStockItem struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of tweets that mention the stock in the period. Replies count too, including a reply that takes the stock from its parent tweet.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TotalUpvotes: Sum of the likes of the tweets.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. It is `null` when no tweet mentions the stock in the period.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It is empty when no tweet mentions the stock in the period. Otherwise it has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueAuthors: Number of distinct authors of the stock's tweets in the period. An author counts once in the whole period, not once per UTC day. The count is the same on `/trending`, `/stock/{ticker}` and `/compare`.
	UniqueAuthors *int64 `json:"unique_authors,omitempty"`
	// UniqueTweets: Number of distinct tweets that mention the stock in the period, counted by tweet ID.
	UniqueTweets int64 `json:"unique_tweets"`
}

// XDailyTrendItem: X/Twitter activity of the stock on one UTC day.
type XDailyTrendItem struct {
	// BearishPct: Percent of the day's tweets labeled `negative`.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of the day's tweets labeled `positive`.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score of the UTC day. It is `null` until the API stores the day's score. The activity fields are filled before that.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Date: UTC day, as `YYYY-MM-DD`.
	Date string `json:"date"`
	// Mentions: Number of tweets that mention the stock on the day.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the day's rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
}

// XHealthResponse: Health of X/Twitter data collection.
type XHealthResponse struct {
	// Error: Error message when the platform is unhealthy.
	Error *string `json:"error,omitempty"`
	// Scheduler: Status of data collection.
	Scheduler *XSchedulerStatus `json:"scheduler,omitempty"`
	// Service: Identifier of the platform, always `x-stocks`.
	Service string `json:"service"`
	// Status: `unhealthy` when the database cannot be read, otherwise `healthy`.
	Status string `json:"status"`
	// TickersTracked: Number of distinct tickers that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TickersTracked *int64 `json:"tickers_tracked,omitempty"`
	// TotalMentions: Number of mentions that the health check counts. The `200` response text of each health endpoint says which ones and what a failed read of the counters returns.
	TotalMentions *int64 `json:"total_mentions,omitempty"`
	// Version: API version.
	Version string `json:"version"`
}

// XMarketSentimentDriver: One of the top 5 stocks in the X/Twitter market sentiment.
type XMarketSentimentDriver struct {
	// BuzzScore: Buzz Score of the stock in the period.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of tweets that mention the stock in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the stock's rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Ticker of the stock.
	Ticker string `json:"ticker"`
}

// XMarketSentimentResponse: X/Twitter market sentiment across all tracked stocks.
type XMarketSentimentResponse struct {
	// ActiveTickers: Number of tickers with mentions in the period.
	ActiveTickers int64 `json:"active_tickers"`
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct"`
	// BuzzScore: Buzz Score of all stock discussion on X/Twitter in the period, measured against the platform's activity in the 90 UTC days before the period's last day. About 50 is normal, 65 is high and 80 or more is unusually high. The weights are volume 45%, breadth 25%, engagement 15% and change 15%. Change compares the period with the equally long period before it. The volume part counts mentions. Breadth grows with the number of active tickers and the author spread. Engagement is likes per mention. When the period ends today, the rest of the day counts like that of a usual day: the median workday of the 28 days before, or on Saturday and Sunday the median weekend day. Sentiment does not change the score. For a period with volume, the baseline is a set of windows as long as the period. One window ends on each of these 90 days. Only full windows count. If the platform's data is too short for 7 full windows, the score covers the longest period with the same last day that has them, if that period and its 7 windows have volume. All other fields cover the whole period. If fewer than 7 of these windows have volume, the API instead computes the score like the Buzz Score of a stock, from the platform's totals. That score includes the author spread.
	BuzzScore *float64 `json:"buzz_score"`
	// Drivers: Top 5 stocks of this platform's `/trending` in the period, with the same `buzz_score`, `mentions` and `sentiment_score`. The list is shorter when fewer stocks have activity.
	Drivers []XMarketSentimentDriver `json:"drivers,omitempty"`
	// Mentions: Number of mentions in the period. A tweet counts once per stock it mentions.
	Mentions int64 `json:"mentions"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount int64 `json:"negative_count"`
	// NeutralCount: Number of neutral mentions, including non-English replies. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount int64 `json:"neutral_count"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount int64 `json:"positive_count"`
	// SentimentScore: Average sentiment score of all rated mentions in the period, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TotalUpvotes: Sum of the likes of the tweets. A tweet counts once per stock it mentions.
	TotalUpvotes int64 `json:"total_upvotes"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// TrendHistory: Market Buzz Score of each UTC day, oldest first, ending with the `to` day. Each value measures its day against the 90 UTC days before that day, so it does not change with the period. It has one value per day of the period but at least 7 values; for a period without activity it can be empty. For a period shorter than 7 days, the first values cover the days before `from`. The last value covers today so far when the period ends today, and counts the rest of the day as usual.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueAuthors: Number of distinct authors in the period. An author counts once in the whole period, not once per UTC day.
	UniqueAuthors int64 `json:"unique_authors"`
	// UniqueTweets: Number of distinct tweets in the period. Each tweet counts once in the whole period.
	UniqueTweets int64 `json:"unique_tweets"`
}

// XRawMentionItem: One tweet that mentions the stock.
type XRawMentionItem struct {
	// Author: Public X/Twitter user name, if collected. Treat it as personal data.
	Author *string `json:"author,omitempty"`
	// CreatedUTC: UTC time when the tweet was written. It ends in `Z`. It is `null` when unknown.
	CreatedUTC *string `json:"created_utc,omitempty"`
	// IsReply: `true` when the tweet is a reply.
	IsReply bool `json:"is_reply"`
	// Likes: Number of likes of the tweet.
	Likes int64 `json:"likes"`
	// ParentTweetID: ID of the parent tweet of a reply.
	ParentTweetID *string `json:"parent_tweet_id,omitempty"`
	// Retweets: Number of retweets of the tweet.
	Retweets int64 `json:"retweets"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the tweet, from -1 bearish to +1 bullish.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TextSnippet: Snippet of the tweet as stored, at most 280 characters.
	TextSnippet string `json:"text_snippet"`
	// TweetID: ID of the tweet.
	TweetID string `json:"tweet_id"`
	// Views: Number of views of the tweet.
	Views *int64 `json:"views,omitempty"`
}

// XRawMentionsResponse: One page of the tweets that mention a stock.
type XRawMentionsResponse struct {
	// Count: Number of matching tweets before `limit` and `offset`. `results` holds only the requested page.
	Count int64 `json:"count"`
	// PeriodDays: Number of days in the period.
	PeriodDays int64 `json:"period_days"`
	// Results: Tweets, newest first.
	Results []XRawMentionItem `json:"results"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
}

// XSchedulerStatus: X/Twitter data collection status.
type XSchedulerStatus struct {
	// ErrorCount: Number of failed collection cycles since the collector started.
	ErrorCount *int64 `json:"error_count,omitempty"`
	// LastScrape: UTC time when the last collection cycle ended, in ISO 8601. It is `null` if no collection cycle has run.
	LastScrape *string `json:"last_scrape,omitempty"`
	// Note: Extra status note, such as why collection is not running.
	Note *string `json:"note,omitempty"`
	// Running: `true` while the collector marks itself as running and has sent a heartbeat within the last 90 minutes. A collector that stops cleanly makes it `false` at once.
	Running bool `json:"running"`
	// ScrapeCount: Number of collection cycles since the collector started.
	ScrapeCount *int64 `json:"scrape_count,omitempty"`
	// SuccessRate: Successful cycles divided by `scrape_count`, from 0 to 1.
	SuccessRate *float64 `json:"success_rate,omitempty"`
}

// XSearchResponse: Search matches with their X/Twitter activity.
type XSearchResponse struct {
	// Count: Number of matches before `limit`.
	Count int64 `json:"count"`
	// PeriodDays: Number of days the `summary` covers. It is always 7.
	PeriodDays int64 `json:"period_days"`
	// Query: Search query as sent.
	Query string `json:"query"`
	// Results: Matches in sort order, at most `limit`.
	Results []XSearchResultItem `json:"results"`
}

// XSearchResultItem: One stock or ETF that matches the search.
type XSearchResultItem struct {
	// Aliases: Other names the search matches.
	Aliases []string `json:"aliases,omitempty"`
	// Country: Country of the company's headquarters.
	Country *string `json:"country,omitempty"`
	// Exchange: Exchange of the listing, such as `NYSE` or `NASDAQ`. It is `Unknown` when the exchange is not known.
	Exchange *string `json:"exchange,omitempty"`
	// Name: Company or ETF name.
	Name string `json:"name"`
	// Sector: Sector of the company.
	Sector *string `json:"sector,omitempty"`
	// Summary: X/Twitter activity of the last 7 UTC days.
	Summary XSearchSummary `json:"summary"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// Type: Asset type, such as `Stock` or `ETF`. It defaults to `Stock`.
	Type *string `json:"type,omitempty"`
}

// XSearchSummary: X/Twitter activity of a search match in the last 7 UTC days.
type XSearchSummary struct {
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of tweets that mention the stock in the last 7 UTC days.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
}

// XStatsResponse: Size of the X/Twitter dataset.
type XStatsResponse struct {
	// MentionsToday: Number of mentions in tweets written since 00:00 UTC today.
	MentionsToday *int64 `json:"mentions_today,omitempty"`
	// SupportedTickers: Number of tickers that X/Twitter Stocks supports.
	SupportedTickers *int64 `json:"supported_tickers,omitempty"`
	// TotalMentions: Number of X/Twitter mentions, all time.
	TotalMentions *int64 `json:"total_mentions,omitempty"`
	// UniqueTickers: Number of distinct tickers with stored mentions.
	UniqueTickers *int64 `json:"unique_tickers,omitempty"`
	// UniqueTickersToday: Number of distinct tickers in tweets written since 00:00 UTC today.
	UniqueTickersToday *int64 `json:"unique_tickers_today,omitempty"`
}

// XStockDetailResponse: X/Twitter activity and sentiment of one stock or ETF in the period.
type XStockDetailResponse struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. It is `null` when `found` is `false`.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// DailyTrend: Mentions, sentiment and Buzz Score of each UTC day in the period, newest first.
	DailyTrend []XDailyTrendItem `json:"daily_trend,omitempty"`
	// Found: `true` when this platform has data for the asset in the period. It is `false` when the asset is supported but has no data in the period. For an unsupported asset, the API returns `404` with the error code `unsupported_ticker`. This field is deprecated. The v2 API drops it. Use `buzz_score` instead, which is `null` when the asset has no data in the period.
	// Deprecated: Retained for API compatibility.
	Found *bool `json:"found,omitempty"`
	// Mentions: Number of tweets that mention the stock in the period. Replies count too, including a reply that takes the stock from its parent tweet.
	Mentions *int64 `json:"mentions,omitempty"`
	// NegativeCount: Number of mentions labeled `negative`. This field is deprecated. Use `bearish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NegativeCount *int64 `json:"negative_count,omitempty"`
	// NeutralCount: Number of neutral mentions, including non-English replies. This field is deprecated. Use `bullish_pct`, `bearish_pct` and `mentions` instead.
	// Deprecated: Retained for API compatibility.
	NeutralCount *int64 `json:"neutral_count,omitempty"`
	// PeriodDays: Number of days in the period.
	PeriodDays *int64 `json:"period_days,omitempty"`
	// PositiveCount: Number of mentions labeled `positive`. This field is deprecated. Use `bullish_pct` with `mentions` instead.
	// Deprecated: Retained for API compatibility.
	PositiveCount *int64 `json:"positive_count,omitempty"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TopAuthors: Top 5 X/Twitter authors of the period by mentions, with their `mentions`, `sentiment_score`, `buzz_score` and the deprecated `count`.
	TopAuthors []XTopAuthor `json:"top_authors,omitempty"`
	// TopTweets: Top 10 tweets of the period, ranked by likes plus retweets.
	TopTweets []XTopTweet `json:"top_tweets,omitempty"`
	// TotalUpvotes: Sum of the likes of the tweets.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description.
	Trend *string `json:"trend,omitempty"`
	// UniqueAuthors: Number of distinct authors of the stock's tweets in the period. An author counts once in the whole period, not once per UTC day. The count is the same on `/trending`, `/stock/{ticker}` and `/compare`.
	UniqueAuthors *int64 `json:"unique_authors,omitempty"`
	// UniqueTweets: Number of distinct tweets that mention the stock in the period, counted by tweet ID.
	UniqueTweets *int64 `json:"unique_tweets,omitempty"`
}

// XTopAuthor: One of the top X/Twitter authors of tweets about the stock.
type XTopAuthor struct {
	// Author: Public X/Twitter user name. Treat it as personal data.
	Author string `json:"author"`
	// BuzzScore: Buzz Score of the stock in this author's tweets in the period. It uses only mentions and engagement, not the other parts of the Buzz Score.
	BuzzScore *float64 `json:"buzz_score,omitempty"`
	// Count: Deprecated copy of `mentions`. Use `mentions` instead.
	// Deprecated: Retained for API compatibility.
	Count int64 `json:"count"`
	// Mentions: Number of the author's tweets that mention the stock in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the author's rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
}

// XTopTweet: One of the top tweets about the stock, by engagement.
type XTopTweet struct {
	// Author: Public X/Twitter user name of the tweet's author, if collected. Treat it as personal data.
	Author *string `json:"author,omitempty"`
	// CreatedAt: UTC time when the tweet was written, in ISO 8601.
	CreatedAt *string `json:"created_at,omitempty"`
	// Likes: Number of likes of the tweet.
	Likes int64 `json:"likes"`
	// Retweets: Number of retweets of the tweet.
	Retweets int64 `json:"retweets"`
	// SentimentLabel: Sentiment label: `positive`, `negative` or `neutral`. It comes from the stored `sentiment_score`. A score of +0.14 or more is `positive`, -0.14 or less is `negative` and anything between is `neutral`. A mention stored under an earlier rule can keep its old label.
	SentimentLabel *string `json:"sentiment_label,omitempty"`
	// SentimentScore: Sentiment score of the tweet, from -1 bearish to +1 bullish. It is `0.0` for a non-English reply.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TextSnippet: Cleaned paragraph of the tweet around the detected ticker. In this list, the API cuts it to 280 characters.
	TextSnippet string `json:"text_snippet"`
	// Views: Number of views of the tweet.
	Views *int64 `json:"views,omitempty"`
}

// XTrendingCountry: A country in the X/Twitter trending list, with the combined metrics of its tickers.
type XTrendingCountry struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions per UTC day of the sector's or country's tickers.
	BuzzScore *float64 `json:"buzz_score"`
	// Country: Name of the country.
	Country string `json:"country"`
	// Mentions: Number of mentions of the sector's or country's tickers in the period.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. The API weights each ticker by its number of mentions.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// TotalUpvotes: Sum of the likes of the tweets. A tweet counts once per ticker it mentions.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueAuthors: Number of distinct authors of the tweets in the period. An author counts once in the whole period, not once per UTC day.
	UniqueAuthors int64 `json:"unique_authors"`
	// UniqueTickers: Number of distinct tickers with mentions.
	UniqueTickers int64 `json:"unique_tickers"`
}

// XTrendingSector: A sector in the X/Twitter trending list, with the combined metrics of its tickers.
type XTrendingSector struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. The API computes it like the Buzz Score of a stock, from the summed mentions per UTC day of the sector's or country's tickers.
	BuzzScore *float64 `json:"buzz_score"`
	// Mentions: Number of mentions of the sector's or country's tickers in the period.
	Mentions int64 `json:"mentions"`
	// Sector: Name of the sector.
	Sector string `json:"sector"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. The API weights each ticker by its number of mentions.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// TopTickers: Top 5 tickers by mentions.
	TopTickers []string `json:"top_tickers"`
	// TotalUpvotes: Sum of the likes of the tweets. A tweet counts once per ticker it mentions.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`.
	TrendHistory []float64 `json:"trend_history"`
	// UniqueAuthors: Number of distinct authors of the tweets in the period. An author counts once in the whole period, not once per UTC day.
	UniqueAuthors int64 `json:"unique_authors"`
	// UniqueTickers: Number of distinct tickers with mentions.
	UniqueTickers int64 `json:"unique_tickers"`
}

// XTrendingStock: A stock or ETF in the X/Twitter trending list.
type XTrendingStock struct {
	// BearishPct: Percent of rated mentions labeled `negative`, the label for a sentiment score of -0.14 or less. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BearishPct *int64 `json:"bearish_pct,omitempty"`
	// BullishPct: Percent of rated mentions labeled `positive`, the label for a sentiment score of +0.14 or more. Neutral mentions count toward the total, so `bullish_pct` and `bearish_pct` can add up to less than 100. It is `null` without a rated mention.
	BullishPct *int64 `json:"bullish_pct,omitempty"`
	// BuzzScore: Buzz Score from 0 to 100. It measures attention, not sentiment. See Buzz Score in the API description. More distinct authors raise the score. An even spread of tweets over the authors raises it too. Without per-author tweet counts, the API uses `unique_authors`. The score is the same on `/trending`, `/stock/{ticker}` and `/compare`.
	BuzzScore *float64 `json:"buzz_score"`
	// CompanyName: Company or ETF name, if known.
	CompanyName *string `json:"company_name,omitempty"`
	// Mentions: Number of tweets that mention the stock in the period. Replies count too, including a reply that takes the stock from its parent tweet.
	Mentions int64 `json:"mentions"`
	// SentimentScore: Average sentiment score of the rated mentions, from -1 bearish to +1 bullish. It is `null` without a rated mention. Non-English replies and replies whose language is unclear count as `0.0`.
	SentimentScore *float64 `json:"sentiment_score,omitempty"`
	// Ticker: Ticker of the stock or ETF.
	Ticker string `json:"ticker"`
	// TotalUpvotes: Sum of the likes of the tweets.
	TotalUpvotes *int64 `json:"total_upvotes,omitempty"`
	// Trend: Direction of activity, not of price or sentiment. See Trend in the API description. Values: rising, falling, stable.
	Trend string `json:"trend"`
	// TrendHistory: Buzz Score of each UTC day, oldest first, ending with the `to` day. It has one value per day of the period but at least 7 values. For a period shorter than 7 days, the first values cover the days before `from`. Each value covers only its own UTC day. A day without activity is `0.0`. The last value covers today so far when the period ends today, so it can differ from `buzz_score`. A day's value equals its `buzz_score` in `daily_trend` of `/stock/{ticker}` once the API stores that day's score.
	TrendHistory []float64 `json:"trend_history,omitempty"`
	// UniqueAuthors: Number of distinct authors of the stock's tweets in the period. An author counts once in the whole period, not once per UTC day. The count is the same on `/trending`, `/stock/{ticker}` and `/compare`.
	UniqueAuthors *int64 `json:"unique_authors,omitempty"`
	// UniqueTweets: Number of distinct tweets that mention the stock in the period, counted by tweet ID.
	UniqueTweets *int64 `json:"unique_tweets,omitempty"`
}
