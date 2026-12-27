import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Image, Pressable, StyleSheet } from 'react-native';

import { queryKeys } from '@/api/client';
import type { Document } from '@/api/generated/models';
import {
  ApartmentsRequestError,
  fetchApartment,
  parseApartmentId,
} from '@/features/apartments/api';
import {
  DocumentsRequestError,
  fetchDocuments,
  removeApartmentDocument,
  saveApartmentDocument,
} from '@/features/documents/api';
import { DocumentForm } from '@/features/documents/components/document-form';
import {
  documentFileRefusalFromUnknown,
  type DocumentFileRefusal,
} from '@/features/documents/file';
import type { DocumentFormValues } from '@/features/documents/schemas';
import { formatReadOn } from '@/features/meters/calendar';
import { getFilePicker } from '@/services/file-picker';
import { downloadObject, ObjectTransferError } from '@/services/object-upload';
import { blobToDataUri, FilePickError, type PickedFile } from '@/services/picked-file';
import { minTouchTarget, photoPreviewSize, radius } from '@/shared/theme/tokens';
import { Button } from '@/shared/ui/button';
import { Card } from '@/shared/ui/card';
import { Screen } from '@/shared/ui/screen';
import { Text } from '@/shared/ui/text';

function typeKey(
  type: Document['type'],
):
  | 'documents.types.contract'
  | 'documents.types.receipt'
  | 'documents.types.warranty'
  | 'documents.types.manual' {
  return `documents.types.${type}`;
}

function visibilityKey(
  visibility: Document['visibility'],
): 'documents.visibilityBoth' | 'documents.visibilityOwn' {
  return visibility === 'own_side' ? 'documents.visibilityOwn' : 'documents.visibilityBoth';
}

function refusalMessageKey(
  refusal: DocumentFileRefusal,
): 'documents.errors.fileTooLarge' | 'documents.errors.fileType' {
  return refusal === 'too_large' ? 'documents.errors.fileTooLarge' : 'documents.errors.fileType';
}

function pickErrorMessageKey(
  error: unknown,
): 'documents.errors.fileTooLarge' | 'documents.errors.fileType' | 'documents.errors.pickFile' {
  if (error instanceof FilePickError) {
    if (error.code === 'too_large') {
      return 'documents.errors.fileTooLarge';
    }
    if (error.code === 'unsupported_type') {
      return 'documents.errors.fileType';
    }
  }
  return 'documents.errors.pickFile';
}

export function DocumentsScreen() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const params = useLocalSearchParams<{ apartmentId?: string | string[] }>();
  const apartmentId = parseApartmentId(params.apartmentId);
  const [actionError, setActionError] = useState<string | null>(null);
  const [pickedFile, setPickedFile] = useState<PickedFile | null>(null);
  const [openedId, setOpenedId] = useState<string | null>(null);

  const apartmentQuery = useQuery({
    queryKey: queryKeys.apartment(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new ApartmentsRequestError(404);
      }
      return fetchApartment(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const documentsQuery = useQuery({
    queryKey: queryKeys.documents(apartmentId ?? ''),
    queryFn: () => {
      if (!apartmentId) {
        throw new DocumentsRequestError(404);
      }
      return fetchDocuments(apartmentId);
    },
    enabled: apartmentId !== null,
  });

  const refreshDocuments = async () => {
    if (!apartmentId) {
      return;
    }
    await queryClient.invalidateQueries({ queryKey: queryKeys.documents(apartmentId) });
  };

  const save = useMutation({
    mutationFn: ({ values, file }: { values: DocumentFormValues; file: PickedFile }) => {
      if (!apartmentId) {
        throw new DocumentsRequestError(404);
      }
      return saveApartmentDocument(apartmentId, values, file);
    },
    onSuccess: async (document) => {
      setPickedFile(null);
      setOpenedId(document.id);
      await refreshDocuments();
      await queryClient.invalidateQueries({ queryKey: queryKeys.object(document.object_id) });
    },
  });

  const remove = useMutation({
    mutationFn: (documentId: string) => {
      if (!apartmentId) {
        throw new DocumentsRequestError(404);
      }
      return removeApartmentDocument(apartmentId, documentId);
    },
    onSuccess: async (_void, documentId) => {
      if (openedId === documentId) {
        setOpenedId(null);
      }
      await refreshDocuments();
    },
  });

  const documents = documentsQuery.data ?? [];
  const opened = documents.find((document) => document.id === openedId) ?? null;
  const openedObjectId = opened?.object_id ?? null;
  const fileQuery = useQuery({
    queryKey: queryKeys.object(openedObjectId ?? ''),
    queryFn: async () => {
      if (!openedObjectId) {
        throw new ObjectTransferError('missing_object');
      }
      const blob = await downloadObject(openedObjectId);
      return { uri: await blobToDataUri(blob), type: blob.type };
    },
    enabled: openedObjectId !== null,
  });

  const busy = save.isPending || remove.isPending;
  const notFound =
    apartmentId === null ||
    (apartmentQuery.error instanceof ApartmentsRequestError &&
      (apartmentQuery.error.status === 404 || apartmentQuery.error.status === 403)) ||
    (documentsQuery.error instanceof DocumentsRequestError &&
      (documentsQuery.error.status === 404 || documentsQuery.error.status === 403));
  const loading =
    (apartmentId !== null && apartmentQuery.isPending) ||
    (apartmentId !== null && documentsQuery.isPending);
  const loadFailed = (apartmentQuery.isError || documentsQuery.isError) && !notFound;
  const openedFile = fileQuery.data;
  const openedIsImage = Boolean(openedFile?.type.startsWith('image/'));

  return (
    <Screen>
      {apartmentId ? (
        <Link href={`/apartments/${apartmentId}`} asChild>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel={t('documents.backToPassport')}
            style={styles.link}
          >
            <Text variant="link">{t('documents.backToPassport')}</Text>
          </Pressable>
        </Link>
      ) : null}
      {loading ? <Text>{t('documents.loading')}</Text> : null}
      {notFound ? <Text accessibilityRole="alert">{t('documents.errors.notFound')}</Text> : null}
      {loadFailed ? (
        <>
          <Text accessibilityRole="alert">{t('documents.errors.load')}</Text>
          <Button
            label={t('documents.retry')}
            onPress={() => {
              void apartmentQuery.refetch();
              void documentsQuery.refetch();
            }}
          />
        </>
      ) : null}
      {apartmentQuery.data && documentsQuery.data ? (
        <>
          <Text variant="title" accessibilityRole="header">
            {t('documents.title')}
          </Text>
          {documents.length === 0 ? <Text>{t('documents.empty')}</Text> : null}
          {documents.map((document) => (
            <Card key={document.id}>
              <Text>
                {t('documents.summary', {
                  title: document.title,
                  type: t(typeKey(document.type)),
                  visibility: t(visibilityKey(document.visibility)),
                })}
              </Text>
              {document.expires_on ? (
                <Text>
                  {t('documents.expiresLabel', { date: formatReadOn(document.expires_on) })}
                </Text>
              ) : null}
              {openedId === document.id && openedFile && openedIsImage ? (
                <Image
                  accessibilityLabel={t('documents.fileAlt')}
                  source={{ uri: openedFile.uri }}
                  style={styles.preview}
                />
              ) : null}
              {openedId === document.id && openedFile && !openedIsImage ? (
                <Text>{t('documents.filePdf')}</Text>
              ) : null}
              {openedId === document.id && fileQuery.isError ? (
                <Text accessibilityRole="alert">{t('documents.errors.loadFile')}</Text>
              ) : null}
              <Button
                label={t('documents.open', { title: document.title })}
                variant="secondary"
                disabled={busy}
                onPress={() => {
                  setActionError(null);
                  setOpenedId(document.id);
                }}
              />
              <Button
                label={t('documents.delete', { title: document.title })}
                variant="secondary"
                disabled={busy}
                onPress={() => {
                  void (async () => {
                    setActionError(null);
                    try {
                      await remove.mutateAsync(document.id);
                    } catch (error) {
                      if (
                        error instanceof DocumentsRequestError &&
                        error.code === 'cannot_delete'
                      ) {
                        setActionError(t('documents.errors.cannotDelete'));
                      } else {
                        setActionError(t('documents.errors.delete'));
                      }
                    }
                  })();
                }}
              />
            </Card>
          ))}
          <Text>{t('documents.fileHint')}</Text>
          <Button
            label={t('documents.attachFile')}
            variant="secondary"
            disabled={busy}
            onPress={() => {
              void (async () => {
                setActionError(null);
                try {
                  const picked = await getFilePicker().pickDocument();
                  if (picked) {
                    setPickedFile(picked);
                  }
                } catch (error) {
                  setActionError(t(pickErrorMessageKey(error)));
                }
              })();
            }}
          />
          {pickedFile ? <Text>{t('documents.fileSelected')}</Text> : null}
          {pickedFile ? (
            <Button
              label={t('documents.clearFile')}
              variant="secondary"
              disabled={busy}
              onPress={() => {
                setPickedFile(null);
              }}
            />
          ) : null}
          <DocumentForm
            pending={busy}
            onSubmit={async (values) => {
              setActionError(null);
              if (!pickedFile) {
                setActionError(t('documents.errors.missingFile'));
                throw new DocumentsRequestError(400, 'missing_file');
              }
              try {
                await save.mutateAsync({ values, file: pickedFile });
              } catch (error) {
                if (error instanceof DocumentsRequestError && error.code === 'too_large') {
                  setActionError(t('documents.errors.fileTooLarge'));
                } else if (
                  error instanceof DocumentsRequestError &&
                  error.code === 'unsupported_type'
                ) {
                  setActionError(t('documents.errors.fileType'));
                } else {
                  const rejected = documentFileRefusalFromUnknown(error);
                  if (rejected) {
                    setActionError(t(refusalMessageKey(rejected)));
                  } else {
                    setActionError(t('documents.errors.save'));
                  }
                }
                throw error;
              }
            }}
          />
          {actionError ? <Text accessibilityRole="alert">{actionError}</Text> : null}
        </>
      ) : null}
    </Screen>
  );
}

const styles = StyleSheet.create({
  link: {
    minHeight: minTouchTarget,
    minWidth: minTouchTarget,
    justifyContent: 'center',
    alignSelf: 'flex-start',
  },
  preview: {
    width: photoPreviewSize,
    height: photoPreviewSize,
    borderRadius: radius.md,
    alignSelf: 'flex-start',
  },
});
