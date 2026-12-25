package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

func TestCheckBytesAcceptsJPEGAndRejectsPDF(t *testing.T) {
	t.Parallel()
	obj, err := domain.NewReserved(
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		domain.PurposeReadingPhoto(),
		"image/jpeg",
		4,
	)
	require.NoError(t, err)

	jpeg := []byte{0xff, 0xd8, 0xff, 0x00}
	size, sum, err := domain.CheckBytes(obj, jpeg)
	require.NoError(t, err)
	assert.Equal(t, int64(4), size)
	assert.Len(t, sum, 64)

	_, _, err = domain.CheckBytes(obj, []byte("%PDF"))
	require.ErrorIs(t, err, domain.ErrPhotoType)

	_, err = domain.NewReserved(obj.ID, obj.ApartmentID, domain.PurposeReadingPhoto(), "application/pdf", 10)
	require.ErrorIs(t, err, domain.ErrPhotoType)

	_, err = domain.ParseDeclaredSize(domain.MaxPhotoBytes + 1)
	require.ErrorIs(t, err, domain.ErrPhotoTooLarge)
}

func TestDocumentAndReceiptAcceptPDFWhilePhotoRejectsIt(t *testing.T) {
	t.Parallel()
	pdf := []byte("%PDF-1.4")
	doc, err := domain.NewReserved(
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		domain.PurposeDocument(),
		"application/pdf",
		int64(len(pdf)),
	)
	require.NoError(t, err)
	size, sum, err := domain.CheckBytes(doc, pdf)
	require.NoError(t, err)
	assert.Equal(t, int64(len(pdf)), size)
	assert.Len(t, sum, 64)

	receipt, err := domain.NewReserved(doc.ID, doc.ApartmentID, domain.PurposePaymentReceipt(), "application/pdf", int64(len(pdf)))
	require.NoError(t, err)
	_, _, err = domain.CheckBytes(receipt, pdf)
	require.NoError(t, err)
}
