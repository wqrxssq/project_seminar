import * as DocumentPicker from 'expo-document-picker';
import * as ImagePicker from 'expo-image-picker';

import type { FilePicker } from '@/services/file-picker-types';
import {
  blobFromUri,
  FilePickError,
  pickedFileFromBlob,
  type PickedFile,
} from '@/services/picked-file';

async function photoFromAsset(asset: ImagePicker.ImagePickerAsset): Promise<PickedFile> {
  const blob = await blobFromUri(asset.uri, asset.file);
  return pickedFileFromBlob({
    uri: asset.uri,
    fileName: asset.fileName ?? null,
    blob,
    allowPdf: false,
  });
}

async function documentFromAsset(asset: DocumentPicker.DocumentPickerAsset): Promise<PickedFile> {
  const blob = await blobFromUri(asset.uri, asset.file);
  return pickedFileFromBlob({
    uri: asset.uri,
    fileName: asset.name,
    blob,
    allowPdf: true,
  });
}

export const expoFilePicker: FilePicker = {
  async pickPhoto() {
    // SDK 58: library launch needs no permission prompt; call from a button press on web.
    const result = await ImagePicker.launchImageLibraryAsync({
      mediaTypes: ['images'],
      allowsEditing: false,
      quality: 1,
    });
    if (result.canceled || result.assets[0] === undefined) {
      return null;
    }
    return photoFromAsset(result.assets[0]);
  },

  async pickDocument() {
    const result = await DocumentPicker.getDocumentAsync({
      type: ['image/jpeg', 'image/png', 'application/pdf'],
      copyToCacheDirectory: true,
      multiple: false,
      base64: false,
    });
    if (result.canceled || result.assets[0] === undefined) {
      return null;
    }
    return documentFromAsset(result.assets[0]);
  },
};

export { FilePickError };
