package seeders

import (
	"context"
	"os"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// content seeds the public website with association copy, published news, and
// a small gallery. It is idempotent so local development can re-seed safely.
func content(ctx context.Context) error {
	author, err := model.Query[models.User]().OrderBy("id").First(ctx)
	if err != nil {
		author, err = factories.User.Create(ctx)
		if err != nil {
			return err
		}
	}

	now := time.Now()
	publishedAt := now.AddDate(0, 0, -2)

	if _, _, err := model.FirstOrCreate[models.CMSPage](ctx,
		db.Values{"slug": "about"},
		db.Values{
			"title":           "About Primeasia Alumni Network",
			"body":            aboutBody,
			"status":          "published",
			"published_at":    publishedAt,
			"author_id":       author.ID,
			"seo_title":       "About PAAN · Primeasia Alumni Network",
			"seo_description": "The association for Primeasia University CSE and CSIT graduates: verified membership, global chapters, mentorship, and transparent governance.",
		},
	); err != nil {
		return err
	}

	for _, article := range articles {
		if _, _, err := model.FirstOrCreate[models.CMSArticle](ctx,
			db.Values{"slug": article.slug},
			db.Values{
				"title":        article.title,
				"excerpt":      article.excerpt,
				"body":         article.body,
				"category":     article.category,
				"status":       "published",
				"published_at": now.Add(-time.Duration(article.days) * 24 * time.Hour),
				"author_id":    author.ID,
			},
		); err != nil {
			return err
		}
	}

	// Early seeds shipped placeholder artwork for these images. Remove any
	// remaining placeholder rows so a re-seed replaces them instead of leaving
	// broken gallery entries behind.
	for _, pattern := range []string{"/media/seed/%.svg", "/media/seed/%.jpg"} {
		if _, err := model.Query[models.CMSMedia]().
			WhereLike("path", pattern, false).
			Delete(ctx); err != nil {
			return err
		}
	}

	for _, image := range gallery {
		size := int64(0)
		if info, err := os.Stat("public" + image.path); err == nil {
			size = info.Size()
		}
		if _, _, err := model.FirstOrCreate[models.CMSMedia](ctx,
			db.Values{"path": image.path},
			db.Values{
				"name":        image.name,
				"mime_type":   image.mime,
				"size_bytes":  size,
				"uploaded_by": author.ID,
			},
		); err != nil {
			return err
		}
	}

	return nil
}

type seededArticle struct {
	title    string
	slug     string
	excerpt  string
	body     string
	category string
	days     int
}

var articles = []seededArticle{
	{
		title:    "Annual reunion returns to the Primeasia campus",
		slug:     "annual-reunion-2026",
		excerpt:  "Three generations of CSE and CSIT graduates return to campus for a day of talks, department tours, and dinner under the banyan trees.",
		category: "Events",
		days:     2,
		body: `The annual PAAN reunion returns to the Primeasia campus on 20 February 2027, bringing together graduates from the first CSE cohort through to the newest alumni.

The day opens with department tours led by current students, followed by a morning panel on careers in artificial intelligence and a chapter fair in the central courtyard. In the afternoon, the association will present its annual report, recognise distinguished alumni, and hold the general members' meeting.

Registration opens in January for verified members. Chapter coordinators are arranging group travel from Chattogram, Sylhet, and Khulna, and the Toronto and London chapters will host watch parties for the keynote.

Tickets include lunch and the evening dinner. Members who need financial assistance can contact the membership office confidentially.`,
	},
	{
		title:    "Dhaka chapter launches monthly career clinic",
		slug:     "dhaka-career-clinic",
		excerpt:  "A free evening clinic pairs early-career graduates with senior alumni for CV reviews, interview practice, and honest career advice.",
		category: "Programmes",
		days:     7,
		body: `The Dhaka chapter is launching a monthly career clinic for graduates in their first five years of work.

Each clinic runs on the last Thursday of the month at the association office. Volunteers from product, engineering, data, and consulting backgrounds review CVs, run short mock interviews, and help members think through their next move. Sessions are limited to twenty members so every participant gets focused time.

The first clinic focuses on breaking into product engineering. Members can reserve a slot through the career board in the member portal; walk-ins are accepted if space allows.

Alumni who would like to mentor at a future clinic can write to the chapter lead through the contact page.`,
	},
	{
		title:    "Mentorship programme opens applications for the 2027 cohort",
		slug:     "mentorship-2027-applications",
		excerpt:  "Six months of structured mentoring for students and early-career graduates, with matched mentors across Bangladesh and the diaspora.",
		category: "Mentorship",
		days:     12,
		body: `Applications for the 2027 mentorship cohort are now open.

The programme matches final-year students and graduates in their first three years of work with alumni mentors for six months. Pairs meet at least once a month, set goals together, and join two cohort-wide sessions on professional communication and career planning.

Mentors commit to roughly three hours a month. The association provides a simple framework, safeguarding guidance, and a coordinator who checks in halfway through the programme.

Apply through the mentorship section of the member portal before 15 January. Applicants who are not yet verified members should begin verification early so their application is not delayed.`,
	},
	{
		title:    "Alumni-funded lab upgrades open for CSE students",
		slug:     "cse-lab-upgrade",
		excerpt:  "A campaign led by the 2012 and 2015 cohorts has equipped two networking labs with new switches, access points, and student workstations.",
		category: "Community",
		days:     21,
		body: `Two networking labs in the CSE department have reopened after an alumni-funded upgrade.

The campaign raised its target in eleven weeks, with contributions from more than 140 graduates and matched support from the department. The labs now have managed switches, enterprise access points, and sixteen student workstations configured for packet analysis and network security exercises.

Faculty will use the labs for the fourth-year networking course and for a new weekend workshop open to alumni who want to refresh their skills.

The association publishes a short expense report for every restricted campaign. Members can review the report in the member portal.`,
	},
	{
		title:    "Call for nominations: Distinguished Alumni Awards 2026",
		slug:     "distinguished-alumni-awards-2026",
		excerpt:  "Nominate graduates whose work in technology, public service, education, or entrepreneurship has made a lasting impact.",
		category: "Recognition",
		days:     30,
		body: `Nominations are open for the 2026 Distinguished Alumni Awards.

The awards recognise graduates who have made a lasting contribution in technology, public service, education, entrepreneurship, or community leadership. Any verified member may nominate another graduate; self-nominations are not accepted.

A review panel made up of the recognition committee and two independent alumni will assess nominations against the published criteria. Decisions are announced at the annual reunion.

Submit nominations through the recognition section of the member portal by 31 January. Please include specific examples of the nominee's impact and, where possible, supporting links.`,
	},
}

var aboutBody = `Primeasia Alumni Network (PAAN) is the independent, association-owned community for graduates of the CSE and CSIT departments at Primeasia University.

The network exists to keep graduates connected to one another, to students, and to the university. It maintains a verified alumni registry, supports chapters in Bangladesh and abroad, runs mentorship and career programmes, and gives members a transparent view of how the association is governed and financed.

What membership means

Membership is verified against the university's academic records. That verification is what makes the directory trustworthy: when a member searches for a classmate, offers a referral, or asks for mentorship, they know the person on the other side is a genuine graduate.

Verification also carries responsibilities. Members agree to the association's code of conduct, keep their professional information accurate, and respect the privacy choices other members make about their profiles.

How the association is run

PAAN is governed by an elected executive committee and supported by standing committees for membership, finance, governance, and recognition. Major decisions, election results, and financial reports are published to members. The platform keeps an audit trail for every privileged action so that stewardship can be reviewed.

Get involved

Alumni can volunteer as mentors, speak at a career clinic, lead a chapter, serve on a committee, or contribute to a restricted campaign. Every contribution of time or money is recorded and reported back to members.

If you graduated from the CSE or CSIT department and have not yet verified your account, start with registration. If you are already a member, sign in to the portal to find your chapter and the next event near you.`

var gallery = []struct{ name, path, mime string }{
	{"Annual general meeting · Dhaka chapter", "/media/gallery/alumni-chapter-agm-dhaka-2026.jpg", "image/jpeg"},
	{"Iftar reunion · Sylhet chapter", "/media/gallery/chapter-iftar-reunion-sylhet-2026.jpg", "image/jpeg"},
	{"Convocation ceremony · Class of 2026", "/media/gallery/convocation-ceremony-2026.jpg", "image/jpeg"},
	{"Graduation day on campus", "/media/gallery/graduation-day-campus-2026.jpg", "image/jpeg"},
	{"Career clinic keynote · Dhaka", "/media/gallery/career-clinic-keynote-dhaka-2026.jpg", "image/jpeg"},
	{"Alumni reunion group photo", "/media/gallery/alumni-reunion-group-photo-2026.jpg", "image/jpeg"},
}
