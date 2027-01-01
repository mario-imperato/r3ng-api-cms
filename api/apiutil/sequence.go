package apiutil

import (
	"context"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/mongolks"
	"github.com/mario-imperato/r3ng-store/store/system/sequence"
	"github.com/rs/zerolog/log"
)

const (
	semLogPackageContext = "api-util"
)

func NewSequenceId(domain, site, sequenceId, format string) (string, error) {
	const semLogContext = semLogPackageContext + "new-sequence"

	seqColl, err := mongolks.GetCollection(context.Background(), mongolks.MongoDbDefaultInstanceName, sequence.CollectionId)
	if err != nil {
		return "", err
	}

	val, err := sequence.SprintfNextVal(seqColl, domain, site, sequence.WithCreateIfMissing(true), sequence.WithSeqId(sequenceId), sequence.WithSeqFormat(format))
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return "", err
	}

	return val, nil
}
