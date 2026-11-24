import { pasteboard } from '@kit.BasicServicesKit';
import { photoAccessHelper } from '@kit.MediaLibraryKit';

export class PickerHelper {
  static async pickImages(maxCount: number = 1): Promise<Array<string>> {
    try {
      const picker = new photoAccessHelper.PhotoViewPicker();
      const opts: photoAccessHelper.PhotoSelectOptions = {
        MIMEType: photoAccessHelper.PhotoViewMIMETypes.IMAGE_TYPE,
        maxSelectNumber: maxCount
      };
      const result = await picker.select(opts);
      return result.photoUris ? result.photoUris : [];
    } catch (_err) {
      return [];
    }
  }

  static async pickVideo(): Promise<string> {
    try {
      const picker = new photoAccessHelper.PhotoViewPicker();
      const opts: photoAccessHelper.PhotoSelectOptions = {
        MIMEType: photoAccessHelper.PhotoViewMIMETypes.VIDEO_TYPE,
        maxSelectNumber: 1
      };
      const result = await picker.select(opts);
      if (result.photoUris && result.photoUris.length > 0) {
        return result.photoUris[0];
      }
      return '';
    } catch (_err) {
      return '';
    }
  }
}

export class ClipboardHelper {
  static copyText(text: string): boolean {
    try {
      const data = pasteboard.createData(pasteboard.MIMETYPE_TEXT_PLAIN, text);
      const sysPasteboard = pasteboard.getSystemPasteboard();
      sysPasteboard.setDataSync(data);
      return true;
    } catch (_err) {
      return false;
    }
  }
}
