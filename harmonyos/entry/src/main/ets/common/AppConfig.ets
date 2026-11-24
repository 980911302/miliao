export class AppColors {
  static readonly PRIMARY: string = '#FF4D6D';
  static readonly PRIMARY_DARK: string = '#E11D48';
  static readonly PRIMARY_SOFT: string = '#FFF1F4';
  static readonly INK: string = '#18181B';
  static readonly SUBTLE: string = '#64748B';
  static readonly MUTED: string = '#94A3B8';
  static readonly BORDER: string = '#F1F5F9';
  static readonly BG: string = '#F8FAFC';
  static readonly CARD: string = '#FFFFFF';
  static readonly VIP_BG: string = '#F5F3FF';
  static readonly VIP_TEXT: string = '#6D28D9';
  static readonly SVIP_BG: string = '#FEF3C7';
  static readonly SVIP_TEXT: string = '#B45309';
  static readonly ONLINE: string = '#10B981';
  static readonly DANGER: string = '#EF4444';
  static readonly INFO: string = '#2563EB';
}

export class SceneOption {
  key: string = '';
  label: string = '';
  emoji: string = '';

  constructor(key: string, label: string, emoji: string) {
    this.key = key;
    this.label = label;
    this.emoji = emoji;
  }
}

export class AppConfig {
  static readonly DEFAULT_BASE_URL: string = 'http://127.0.0.1:8000';
  static readonly CLIENT_VERSION: string = '1.0.0';
  static readonly REQUEST_TIMEOUT_MS: number = 15000;
  static readonly WS_HEARTBEAT_MS: number = 25000;

  static readonly SCENES: Array<SceneOption> = [
    new SceneOption('travel', '同城旅游', '✈️'),
    new SceneOption('karaoke', '蹦迪K歌', '🎤'),
    new SceneOption('tea', '下午茶', '☕'),
    new SceneOption('movie', '看电影', '🎬'),
    new SceneOption('game', '游戏开黑', '🎮')
  ];
}
