package notification

import (
	"strings"
	"time"
)

// Bangladesh has one time zone, without summer time.
var dhaka = time.FixedZone("Asia/Dhaka", 6*3600)

const clock = "3:04 PM"

// period writes "Thu, 31 Dec 2026, 9:00 AM – 11:00 AM", as the website does.
func period(from, to time.Time) string {
	return from.In(dhaka).Format("Mon, 2 Jan 2006, "+clock) + " – " + to.In(dhaka).Format(clock)
}

// taka turns an amount from the database, such as "125000.00", into "৳1,25,000". It stays text.
func taka(amount string) string {
	whole, paisa, _ := strings.Cut(amount, ".")
	for i, step := len(whole)-3, 2; i > 0; i -= step {
		whole = whole[:i] + "," + whole[i:]
	}
	if strings.Trim(paisa, "0") != "" {
		return "৳" + whole + "." + paisa
	}
	return "৳" + whole
}
