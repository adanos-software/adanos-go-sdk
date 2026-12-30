package adanos

import (
	"net/url"
	"strconv"
)

// PeriodOptions selects the query parameters sent to the API. Nil fields are omitted.
type PeriodOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days *int
}

func (o *PeriodOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	return q
}

// TrendingOptions selects the query parameters sent to the API. Nil fields are omitted.
type TrendingOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
	Type   *string
}

func (o *TrendingOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	if o.Type != nil {
		q.Set("type", *o.Type)
	}
	return q
}

// TrendingGroupOptions selects the query parameters sent to the API. Nil fields are omitted.
type TrendingGroupOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
}

func (o *TrendingGroupOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	return q
}

// SubredditTrendingOptions selects the UTC dates, page and subreddit filter.
type SubredditTrendingOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
	// Subreddits is a comma-separated list of up to 25 names with optional r/ prefixes.
	Subreddits *string
}

func (o *SubredditTrendingOptions) query() url.Values {
	if o == nil {
		return url.Values{}
	}
	group := TrendingGroupOptions{From: o.From, To: o.To, Days: o.Days, Limit: o.Limit, Offset: o.Offset}
	q := group.query()
	if o.Subreddits != nil {
		q.Set("subreddits", *o.Subreddits)
	}
	return q
}

// NewsTrendingOptions selects the query parameters sent to the API. Nil fields are omitted.
type NewsTrendingOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
	Type   *string
	Source *string
}

func (o *NewsTrendingOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	if o.Type != nil {
		q.Set("type", *o.Type)
	}
	if o.Source != nil {
		q.Set("source", *o.Source)
	}
	return q
}

// NewsTrendingGroupOptions selects the query parameters sent to the API. Nil fields are omitted.
type NewsTrendingGroupOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
	Source *string
}

func (o *NewsTrendingGroupOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	if o.Source != nil {
		q.Set("source", *o.Source)
	}
	return q
}

// MentionsOptions selects the query parameters sent to the API. Nil fields are omitted.
type MentionsOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days   *int
	Limit  *int
	Offset *int
}

func (o *MentionsOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	return q
}

// RedditMentionsOptions selects the query parameters sent to the API. Nil fields are omitted.
type RedditMentionsOptions struct {
	From *string
	To   *string
	// Days is the number of UTC days in the window.
	//
	// Deprecated: Use From and To. The API accepts days until version 2.0.0.
	Days             *int
	Limit            *int
	Offset           *int
	IncludeInherited *bool
}

func (o *RedditMentionsOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.From != nil {
		q.Set("from", *o.From)
	}
	if o.To != nil {
		q.Set("to", *o.To)
	}
	if o.Days != nil {
		q.Set("days", strconv.Itoa(*o.Days))
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.Itoa(*o.Offset))
	}
	if o.IncludeInherited != nil {
		q.Set("include_inherited", strconv.FormatBool(*o.IncludeInherited))
	}
	return q
}

// SearchOptions selects the query parameters sent to the API. Nil fields are omitted.
type SearchOptions struct {
	Limit *int
}

func (o *SearchOptions) query() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.Itoa(*o.Limit))
	}
	return q
}

// SentimentAnalyzeOptions selects an optional analysis target.
type SentimentAnalyzeOptions struct{ Target *string }
