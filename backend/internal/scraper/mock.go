package scraper

import "time"

// MockItems returns a small built-in fallback when mock mode is on but
// data/mock_regulations.json is missing or invalid. For demos and hot-reload
// editing, prefer the JSON file (re-read on every ingest — no server restart).
func MockItems() []Item {
	now := time.Now()
	mk := func(src, title, url, excerpt string, daysAgo int) Item {
		t := now.AddDate(0, 0, -daysAgo)
		return Item{
			Source:        src,
			Title:         title,
			URL:           url,
			PublishedDate: &t,
			Excerpt:       excerpt,
		}.withHashes()
	}
	out := []Item{
		mk(SourceRBI,
			"Master Direction on Know Your Customer (KYC) — 2026 Amendment",
			"https://www.rbi.org.in/mock/kyc-2026-amendment",
			"RBI issues updated Master Direction on KYC, requiring all REs to implement video-based customer identification (V-CIP) for new accounts within 90 days. Enhanced due diligence required for politically exposed persons and high-risk customers.",
			2),
		mk(SourceRBI,
			"Guidelines on Default Loss Guarantee (DLG) in Digital Lending",
			"https://www.rbi.org.in/mock/dlg-digital-lending",
			"RBI permits regulated entities to enter DLG arrangements subject to a 5% cap of outstanding loan portfolio. NBFCs must disclose DLG terms to borrowers and maintain capital buffers accordingly.",
			5),
		mk(SourceRBI,
			"Framework for Compromise Settlements and Technical Write-offs",
			"https://www.rbi.org.in/mock/compromise-settlements",
			"Standardized framework permitting banks to undertake compromise settlements for wilful defaulters subject to board-approved policy and a 12-month cooling-off period before re-lending.",
			9),
		mk(SourceSEBI,
			"Enhanced Disclosure Requirements for Foreign Portfolio Investors",
			"https://www.sebi.gov.in/mock/fpi-enhanced-disclosure",
			"SEBI mandates granular look-through disclosure for FPIs holding >50% of Indian equity in a single corporate group or with AUM > INR 25,000 cr. Non-compliance triggers forced liquidation within 180 days.",
			1),
		mk(SourceSEBI,
			"Mutual Fund Lite Regulations for Passive Schemes",
			"https://www.sebi.gov.in/mock/mf-lite-regulations",
			"Lighter-touch regime for AMCs running only passive (index-tracking) schemes. Lower net-worth requirement of INR 35 cr and simplified compliance officer requirements.",
			6),
		mk(SourceSEBI,
			"Timelines for Settlement of Running Account Funds",
			"https://www.sebi.gov.in/mock/running-account-settlement",
			"Stock brokers required to settle running account funds of clients on the first Friday of every quarter. Violations attract monetary penalty of INR 30 lakh per instance.",
			12),
	}
	return out
}
