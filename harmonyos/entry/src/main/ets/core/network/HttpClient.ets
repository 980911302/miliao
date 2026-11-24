import { http } from '@kit.NetworkKit';
import { Envelope } from '../../api/Models';
import { AppConfig } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';

export class QueryParam {
  key: string = '';
  value: string = '';

  constructor(key: string, value: string) {
    this.key = key;
    this.value = value;
  }
}

export class ApiError extends Error {
  code: number = 0;
  requestId: string = '';

  constructor(code: number, message: string, requestId: string = '') {
    super(message);
    this.code = code;
    this.requestId = requestId;
  }
}

type SessionInvalidHandler = (code: number, message: string) => void;

export class HttpClient {
  private static sessionInvalidHandler: SessionInvalidHandler | undefined = undefined;

  static setSessionInvalidHandler(handler: SessionInvalidHandler): void {
    HttpClient.sessionInvalidHandler = handler;
  }

  static buildQuery(params: Array<QueryParam>): string {
    const parts: Array<string> = [];
    for (let i = 0; i < params.length; i++) {
      const p = params[i];
      if (p.value.length > 0) {
        parts.push(encodeURIComponent(p.key) + '=' + encodeURIComponent(p.value));
      }
    }
    return parts.length > 0 ? '?' + parts.join('&') : '';
  }

  private static resolveMethod(method: string): http.RequestMethod {
    switch (method.toUpperCase()) {
      case 'POST':
        return http.RequestMethod.POST;
      case 'PUT':
        return http.RequestMethod.PUT;
      case 'DELETE':
        return http.RequestMethod.DELETE;
      default:
        return http.RequestMethod.GET;
    }
  }

  static async request<T>(
    method: string,
    path: string,
    body?: Object,
    query?: Array<QueryParam>
  ): Promise<T> {
    const req = http.createHttp();
    const qs = query ? HttpClient.buildQuery(query) : '';
    const fullUrl = StorageService.getBaseUrl() + path + qs;
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      'X-Device-ID': StorageService.getDeviceId(),
      'X-Client-Version': AppConfig.CLIENT_VERSION
    };
    const token = StorageService.getToken();
    if (token.length > 0) {
      headers['Authorization'] = 'Bearer ' + token;
    }

    const opts: http.HttpRequestOptions = {
      method: HttpClient.resolveMethod(method),
      header: headers,
      expectDataType: http.HttpDataType.STRING,
      connectTimeout: AppConfig.REQUEST_TIMEOUT_MS,
      readTimeout: AppConfig.REQUEST_TIMEOUT_MS
    };
    if (method.toUpperCase() !== 'GET') {
      opts.extraData = body !== undefined ? JSON.stringify(body) : '{}';
    }

    try {
      const resp = await req.request(fullUrl, opts);
      const raw = typeof resp.result === 'string' ? resp.result : JSON.stringify(resp.result);
      let envelope: Envelope<T> | undefined = undefined;
      try {
        envelope = JSON.parse(raw) as Envelope<T>;
      } catch (_err) {
        throw new ApiError(10099, `服务响应格式异常 (HTTP ${resp.responseCode})`);
      }
      if (!envelope) {
        throw new ApiError(10099, '服务无响应');
      }
      if (envelope.code !== 0) {
        if ((envelope.code === 10002 || envelope.code === 10103 || envelope.code === 10104) &&
          HttpClient.sessionInvalidHandler && token.length > 0) {
          HttpClient.sessionInvalidHandler(envelope.code, envelope.message);
        }
        throw new ApiError(envelope.code, envelope.message, envelope.requestId);
      }
      if (envelope.data === null || envelope.data === undefined) {
        return new Object() as T;
      }
      return envelope.data;
    } catch (err) {
      if (err instanceof ApiError) {
        throw err;
      }
      throw new ApiError(10099, `网络请求失败: ${(err as Error).message}`);
    } finally {
      try {
        req.destroy();
      } catch (_err) {
        // Ignore cleanup errors.
      }
    }
  }

  static async putBinary(url: string, headers: Record<string, string>, payload: ArrayBuffer): Promise<void> {
    const req = http.createHttp();
    try {
      const resp = await req.request(url, {
        method: http.RequestMethod.PUT,
        header: headers,
        extraData: payload,
        connectTimeout: 30000,
        readTimeout: 60000
      });
      if (resp.responseCode < 200 || resp.responseCode >= 300) {
        throw new ApiError(10099, `媒体直传失败 (HTTP ${resp.responseCode})`);
      }
    } catch (err) {
      if (err instanceof ApiError) {
        throw err;
      }
      throw new ApiError(10099, `媒体直传异常: ${(err as Error).message}`);
    } finally {
      try {
        req.destroy();
      } catch (_err) {
        // Ignore cleanup errors.
      }
    }
  }
}
