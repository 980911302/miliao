export class PathParam {
  key: string = '';
  value: string = '';

  constructor(key: string, value: string) {
    this.key = key;
    this.value = value;
  }
}

export class FormatUtil {
  static replacePath(template: string, params: Array<PathParam>): string {
    let result = template;
    for (let i = 0; i < params.length; i++) {
      const p = params[i];
      result = result.replace('{' + p.key + '}', encodeURIComponent(p.value));
    }
    return result;
  }

  static formatFenYuan(fen: number): string {
    const yuan = fen / 100;
    return '¥' + yuan.toFixed(fen % 100 === 0 ? 0 : 2);
  }

  static formatRelativeOnline(online: boolean, lastActiveAt: number): string {
    if (online) {
      return '在线';
    }
    if (lastActiveAt <= 0) {
      return '近期活跃';
    }
    const nowSec = Math.floor(Date.now() / 1000);
    const diff = nowSec - lastActiveAt;
    if (diff < 60) {
      return '刚刚在线';
    }
    if (diff < 3600) {
      return Math.floor(diff / 60).toString() + '分钟前活跃';
    }
    if (diff < 86400) {
      return Math.floor(diff / 3600).toString() + '小时前活跃';
    }
    const days = Math.floor(diff / 86400);
    if (days <= 3) {
      return '离线' + days.toString() + '天前';
    }
    return '3天前在线';
  }

  static formatUnixDateTime(tsSec: number): string {
    if (tsSec <= 0) {
      return '';
    }
    const d = new Date(tsSec * 1000);
    const m = (d.getMonth() + 1).toString().padStart(2, '0');
    const day = d.getDate().toString().padStart(2, '0');
    const hh = d.getHours().toString().padStart(2, '0');
    const mm = d.getMinutes().toString().padStart(2, '0');
    return `${m}-${day} ${hh}:${mm}`;
  }

  static formatUnixDate(tsSec: number): string {
    if (tsSec <= 0) {
      return '';
    }
    const d = new Date(tsSec * 1000);
    const yyyy = d.getFullYear().toString();
    const m = (d.getMonth() + 1).toString().padStart(2, '0');
    const day = d.getDate().toString().padStart(2, '0');
    return `${yyyy}-${m}-${day}`;
  }

  static formatDaysLeft(expiresAt: number | null, isPermanent: boolean): string {
    if (isPermanent) {
      return '永久有效';
    }
    if (expiresAt === null || expiresAt <= 0) {
      return '未开通';
    }
    const diff = expiresAt - Math.floor(Date.now() / 1000);
    if (diff <= 0) {
      return '已过期';
    }
    const days = Math.max(1, Math.ceil(diff / 86400));
    return `剩 ${days} 天`;
  }

  static calcTripSummary(startsOn: string, endsOn: string): string {
    const startMs = Date.parse(startsOn);
    const endMs = Date.parse(endsOn);
    if (Number.isNaN(startMs) || Number.isNaN(endMs) || endMs < startMs) {
      return '请检查起止日期';
    }
    const days = Math.floor((endMs - startMs) / 86400000) + 1;
    const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
    const sd = new Date(startMs);
    const ed = new Date(endMs);
    return `${weekdays[sd.getDay()]}出发 · ${weekdays[ed.getDay()]}结束 · 共 ${days} 天`;
  }

  static formatSex(sex: string): string {
    return sex === 'female' ? '女神' : '帅锅';
  }

  static formatSceneLabel(scene: string): string {
    switch (scene) {
      case 'travel':
        return '同城旅游';
      case 'karaoke':
        return '蹦迪K歌';
      case 'tea':
        return '下午茶';
      case 'movie':
        return '看电影';
      case 'game':
        return '游戏开黑';
      default:
        return scene;
    }
  }

  static formatDistance(distanceKm: number | null): string {
    if (distanceKm === null) {
      return '';
    }
    if (distanceKm < 1) {
      return Math.max(100, Math.round(distanceKm * 1000)).toString() + 'm';
    }
    return distanceKm.toFixed(1) + 'km';
  }

  static formatActionLabel(action: string): string {
    switch (action) {
      case 'wechat':
        return '解锁微信';
      case 'chat':
        return '发起聊天';
      case 'video':
        return '观看视频';
      default:
        return action;
    }
  }

  static formatOrderStatus(status: string): string {
    switch (status) {
      case 'paid':
        return '已支付';
      case 'pending':
        return '待支付';
      case 'failed':
        return '失败';
      case 'closed':
        return '已关闭';
      default:
        return status;
    }
  }
}
