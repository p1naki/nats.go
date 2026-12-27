// Copyright 2020-2022 The NATS Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package parser

import (
	"errors"
	"fmt"
	"strings"
)

const (
	AckDomainTokenPos = iota + 2
	AckAccHashTokenPos
	AckStreamTokenPos
	AckConsumerTokenPos
	AckNumDeliveredTokenPos
	AckStreamSeqTokenPos
	AckConsumerSeqTokenPos
	AckTimestampSeqTokenPos
	AckNumPendingTokenPos
)

const v1TokenCounts, v2TokenCounts = 9, 12

var ErrInvalidSubjectFormat = errors.New("invalid format of ACK subject")

// Quick parser for positive numbers in ack reply encoding.
// NOTE: This parser does not detect uint64 overflow
func ParseNum(d string) (n uint64) {
	for i := 0; i < len(d); i++ {
		digit := d[i] - '0'
		if digit > 9 {
			return 0
		}
		n = n*10 + uint64(digit)
	}
	return
}

func GetMetadataFields(subject string) (tokens [AckNumPendingTokenPos + 1]string, err error) {
	//
	// Newer server will include the domain name and account hash in the subject,
	// and a token at the end.
	//
	// Old subject was:
	// $JS.ACK.<stream>.<consumer>.<delivered>.<sseq>.<cseq>.<tm>.<pending>
	//
	// New subject would be:
	// $JS.ACK.<domain>.<account hash>.<stream>.<consumer>.<delivered>.<sseq>.<cseq>.<tm>.<pending>.<a token with a random value>
	//
	// v1 has 9 tokens, v2 has 12, but we must not be strict on the 12th since
	// it may be removed in the future. Also, the library has no use for it.
	// The point is that a v2 ACK subject is valid if it has at least 11 tokens.
	//
	tokensLen := strings.Count(subject, ".") + 1
	// If lower than 9 or more than 9 but less than 11, report an error
	if tokensLen < v1TokenCounts || (tokensLen > v1TokenCounts && tokensLen < v2TokenCounts-1) {
		return tokens, ErrInvalidSubjectFormat
	}
	subject, ok := strings.CutPrefix(subject, "$JS.ACK.")
	if !ok {
		return tokens, fmt.Errorf("%w: subject should start with $JS.ACK", ErrInvalidSubjectFormat)
	}
	tokens[0], tokens[1] = "$JS", "ACK"
	// V1 has no domain or account hash. Leave those slots empty.
	start := AckDomainTokenPos
	if tokensLen == v1TokenCounts {
		start = AckStreamTokenPos
	}
	for i := start; i < len(tokens); i++ {
		tokens[i], subject, _ = strings.Cut(subject, ".")
	}
	// If domain is "_", replace with empty value.
	if tokens[AckDomainTokenPos] == "_" {
		tokens[AckDomainTokenPos] = ""
	}
	return tokens, nil
}
