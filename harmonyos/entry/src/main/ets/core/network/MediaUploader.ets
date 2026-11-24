import { fileIo as fs } from '@kit.CoreFileKit';
import { ApiRoutes } from '../../api/ApiRoutes';
import { MediaCompleteReq, MediaCompleteRes, MediaPresignReq, MediaPresignRes } from '../../api/Models';
import { ApiError, HttpClient } from './HttpClient';

export class MediaUploader {
  static inferContentType(uri: string, fallback: string): string {
    const lower = uri.toLowerCase();
    if (lower.endsWith('.mp4') || lower.endsWith('.mov')) {
      return 'video/mp4';
    }
    if (lower.endsWith('.png')) {
      return 'image/png';
    }
    if (lower.endsWith('.webp')) {
      return 'image/webp';
    }
    if (lower.endsWith('.jpg') || lower.endsWith('.jpeg')) {
      return 'image/jpeg';
    }
    return fallback;
  }

  static readUriBytes(uri: string): ArrayBuffer {
    try {
      const file = fs.openSync(uri, fs.OpenMode.READ_ONLY);
      try {
        const stat = fs.statSync(file.fd);
        const buf = new ArrayBuffer(stat.size);
        fs.readSync(file.fd, buf);
        return buf;
      } finally {
        try {
          fs.closeSync(file);
        } catch (_err) {
          // Ignore close error.
        }
      }
    } catch (_err) {
      throw new ApiError(10001, '无法读取所选媒体文件');
    }
  }

  static async uploadUri(uri: string, purpose: string, defaultMime: string = 'image/jpeg'): Promise<MediaCompleteRes> {
    const buf = MediaUploader.readUriBytes(uri);
    const contentType = MediaUploader.inferContentType(uri, defaultMime);
    return MediaUploader.uploadBuffer(buf, purpose, contentType);
  }

  static async uploadBuffer(
    buf: ArrayBuffer,
    purpose: string,
    contentType: string = 'image/jpeg'
  ): Promise<MediaCompleteRes> {
    if (buf.byteLength <= 0) {
      throw new ApiError(10001, '文件内容为空');
    }
    const presignReq: MediaPresignReq = {
      contentType: contentType,
      purpose: purpose,
      sizeBytes: buf.byteLength
    };
    const signed = await HttpClient.request<MediaPresignRes>('POST', ApiRoutes.POST_APP_V1_MEDIA_PRESIGN, presignReq);
    const uploadHeaders: Record<string, string> = signed.headers ? signed.headers : {};
    if (!uploadHeaders['Content-Type']) {
      uploadHeaders['Content-Type'] = contentType;
    }
    await HttpClient.putBinary(signed.uploadUrl, uploadHeaders, buf);

    const completeReq: MediaCompleteReq = {
      objectKey: signed.objectKey
    };
    const done = await HttpClient.request<MediaCompleteRes>('POST', ApiRoutes.POST_APP_V1_MEDIA_COMPLETE, completeReq);
    if (!done.safe) {
      throw new ApiError(10204, '媒体内容安全校验未通过');
    }
    return done;
  }
}
