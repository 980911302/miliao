import { common } from '@kit.AbilityKit';
import { preferences } from '@kit.ArkData';
import { util } from '@kit.ArkTS';
import { AppConfig } from './AppConfig';

const PREF_NAME: string = 'miliao_prefs';
const KEY_TOKEN: string = 'auth_token';
const KEY_EXPIRES_AT: string = 'auth_expires_at';
const KEY_USER_ID: string = 'auth_user_id';
const KEY_ONBOARD_STEP: string = 'auth_onboard_step';
const KEY_DEVICE_ID: string = 'device_id';
const KEY_TERMS_AGREED: string = 'terms_agreed';
const KEY_LOC_PROMPTED: string = 'location_prompted';
const KEY_BASE_URL: string = 'api_base_url';
const KEY_FILTER_SEX: string = 'filter_sex';
const KEY_FILTER_CITY: string = 'filter_city';

export class FilterPreference {
  sex: string = '';
  city: string = '';

  constructor(sex: string, city: string) {
    this.sex = sex;
    this.city = city;
  }
}

export class StorageService {
  private static appContext: common.UIAbilityContext | undefined = undefined;
  private static pref: preferences.Preferences | undefined = undefined;
  private static memMap: Map<string, string> = new Map<string, string>();

  static init(context: common.UIAbilityContext): void {
    StorageService.appContext = context;
    try {
      StorageService.pref = preferences.getPreferencesSync(context, { name: PREF_NAME });
    } catch (_err) {
      StorageService.pref = undefined;
    }
  }

  static getContext(): common.UIAbilityContext | undefined {
    return StorageService.appContext;
  }

  private static getString(key: string, fallback: string): string {
    if (StorageService.pref) {
      try {
        const val = StorageService.pref.getSync(key, fallback);
        if (typeof val === 'string') {
          return val;
        }
      } catch (_err) {
        return fallback;
      }
    }
    const mem = StorageService.memMap.get(key);
    return mem !== undefined ? mem : fallback;
  }

  private static putString(key: string, value: string): void {
    StorageService.memMap.set(key, value);
    if (StorageService.pref) {
      try {
        StorageService.pref.putSync(key, value);
        StorageService.pref.flushSync();
      } catch (_err) {
        // Fallback to in-memory map on preview/unit test hosts.
      }
    }
  }

  static getDeviceId(): string {
    let existing = StorageService.getString(KEY_DEVICE_ID, '');
    if (existing.length > 0) {
      return existing;
    }
    try {
      existing = 'hm-' + util.generateRandomUUID(true).replace(/-/g, '');
    } catch (_err) {
      existing = 'hm-' + Date.now().toString();
    }
    StorageService.putString(KEY_DEVICE_ID, existing);
    return existing;
  }

  static getToken(): string {
    return StorageService.getString(KEY_TOKEN, '');
  }

  static getUserId(): number {
    const raw = StorageService.getString(KEY_USER_ID, '0');
    const parsed = Number(raw);
    return Number.isNaN(parsed) ? 0 : parsed;
  }

  static getOnboardingStep(): number {
    const raw = StorageService.getString(KEY_ONBOARD_STEP, '0');
    const parsed = Number(raw);
    return Number.isNaN(parsed) ? 0 : parsed;
  }

  static setOnboardingStep(step: number): void {
    StorageService.putString(KEY_ONBOARD_STEP, step.toString());
  }

  static setAuth(token: string, expiresAt: number, userId: number, onboardingStep: number): void {
    StorageService.putString(KEY_TOKEN, token);
    StorageService.putString(KEY_EXPIRES_AT, expiresAt.toString());
    StorageService.putString(KEY_USER_ID, userId.toString());
    StorageService.putString(KEY_ONBOARD_STEP, onboardingStep.toString());
  }

  static clearAuth(): void {
    StorageService.putString(KEY_TOKEN, '');
    StorageService.putString(KEY_EXPIRES_AT, '0');
    StorageService.putString(KEY_USER_ID, '0');
    StorageService.putString(KEY_ONBOARD_STEP, '0');
  }

  static isTermsAgreed(): boolean {
    return StorageService.getString(KEY_TERMS_AGREED, 'false') === 'true';
  }

  static setTermsAgreed(agreed: boolean): void {
    StorageService.putString(KEY_TERMS_AGREED, agreed ? 'true' : 'false');
  }

  static isLocationPrompted(): boolean {
    return StorageService.getString(KEY_LOC_PROMPTED, 'false') === 'true';
  }

  static setLocationPrompted(prompted: boolean): void {
    StorageService.putString(KEY_LOC_PROMPTED, prompted ? 'true' : 'false');
  }

  static terminateApp(): void {
    if (StorageService.appContext) {
      try {
        StorageService.appContext.terminateSelf();
      } catch (_err) {
        // Ignore terminate error in test host.
      }
    }
  }

  static getBaseUrl(): string {
    const raw = StorageService.getString(KEY_BASE_URL, AppConfig.DEFAULT_BASE_URL);
    return raw.length > 0 ? raw : AppConfig.DEFAULT_BASE_URL;
  }

  static setBaseUrl(url: string): void {
    let cleaned = url.trim();
    while (cleaned.endsWith('/')) {
      cleaned = cleaned.slice(0, cleaned.length - 1);
    }
    if (cleaned.length > 0) {
      StorageService.putString(KEY_BASE_URL, cleaned);
    }
  }

  static getWsBaseUrl(): string {
    const base = StorageService.getBaseUrl();
    if (base.startsWith('https://')) {
      return 'wss://' + base.slice(8);
    }
    if (base.startsWith('http://')) {
      return 'ws://' + base.slice(7);
    }
    return base;
  }

  static getFilterPref(): FilterPreference {
    return new FilterPreference(
      StorageService.getString(KEY_FILTER_SEX, ''),
      StorageService.getString(KEY_FILTER_CITY, '')
    );
  }

  static setFilterPref(sex: string, city: string): void {
    StorageService.putString(KEY_FILTER_SEX, sex);
    StorageService.putString(KEY_FILTER_CITY, city);
  }
}
