export class AppColors {
  static readonly PRIMARY: string = '#FF4D6D';
  static readonly PRIMARY_LIGHT: string = '#FF758F';
  static readonly PRIMARY_DARK: string = '#E11D48';
  static readonly PRIMARY_SOFT: string = '#FFF0F3';
  static readonly INK: string = '#12141D';
  static readonly SUBTLE: string = '#525866';
  static readonly MUTED: string = '#8E95A6';
  static readonly BORDER: string = '#ECEEF4';
  static readonly BG: string = '#F6F7FB';
  static readonly CARD: string = '#FFFFFF';
  static readonly VIP_BG: string = '#F3EEFF';
  static readonly VIP_TEXT: string = '#6D28D9';
  static readonly SVIP_DARK: string = '#1C1917';
  static readonly SVIP_GOLD: string = '#F6D365';
  static readonly SVIP_BG: string = '#FEF3C7';
  static readonly SVIP_TEXT: string = '#92400E';
  static readonly ONLINE: string = '#10B981';
  static readonly DANGER: string = '#EF4444';
  static readonly INFO: string = '#0EA5E9';
}

export class SceneOption {
  key: string = '';
  label: string = '';
  tag: string = '';
  accent: string = '';

  constructor(key: string, label: string, tag: string, accent: string) {
    this.key = key;
    this.label = label;
    this.tag = tag;
    this.accent = accent;
  }
}

export class AppConfig {
  static readonly IS_DEBUG: boolean = false;
  static readonly DEFAULT_BASE_URL: string = 'http://124.220.167.121';
  static readonly CLIENT_VERSION: string = '1.0.0';
  static readonly REQUEST_TIMEOUT_MS: number = 15000;
  static readonly WS_HEARTBEAT_MS: number = 25000;

  static readonly SCENES: Array<SceneOption> = [
    new SceneOption('travel', '同城伴游', 'TRV', '#FF4D6D'),
    new SceneOption('karaoke', '微醺K歌', 'KTV', '#8B5CF6'),
    new SceneOption('tea', '精致下午茶', 'TEA', '#F59E0B'),
    new SceneOption('movie', '私人影院', 'MOV', '#0EA5E9'),
    new SceneOption('game', '电竞开黑', 'GAM', '#10B981')
  ];
}
