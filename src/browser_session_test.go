package main

import "testing"

func TestSessionRenewalResponseIsSpecific(t *testing.T) {
	cases := []struct { body string; want bool }{
		{`{"message":"cannot open any more capsules"}`, true},
		{`{"error":"session expired; please login again"}`, true},
		{`{"message":"not enough tokens"}`, false},
		{`{"error":"invalid capsule"}`, false},
		{`{"message":"bad request"}`, false},
	}
	for _, tc := range cases {
		if got := isSessionRenewalResponse([]byte(tc.body)); got != tc.want {
			t.Errorf("isSessionRenewalResponse(%q) = %v, want %v", tc.body, got, tc.want)
		}
	}
}
