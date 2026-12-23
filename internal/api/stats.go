// SPDX-License-Identifier: Apache-2.0

package api

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/metrics"
)

// stats are the counters of the contact form.
type stats struct {
	submissions *prometheus.CounterVec
	mailsSent   prometheus.Counter
	ceilingHits prometheus.Counter
}

func newStats(r *metrics.Registry) *stats {
	st := &stats{
		submissions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "ostendorf_tech_contact_submissions_total",
			Help: "Contact form submissions by outcome code. ok is a sent mail, honeypot a dropped one.",
		}, []string{"code"}),
		mailsSent: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ostendorf_tech_contact_mails_sent_total",
			Help: "Mails the contact form handed to the SMTP server.",
		}),
		ceilingHits: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "ostendorf_tech_contact_mail_ceiling_hits_total",
			Help: "Submissions refused because the mails per hour ceiling was full.",
		}),
	}
	r.MustRegister(st.submissions, st.mailsSent, st.ceilingHits)
	return st
}
