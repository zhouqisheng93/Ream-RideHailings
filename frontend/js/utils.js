/**
 * 滴滴出行乘客端 - 工具函数
 */
const Utils = {
    /** 格式化距离 */
    formatDistance(meters) {
        if (!meters && meters !== 0) return '--';
        if (meters < 1000) return Math.round(meters) + 'm';
        return (meters / 1000).toFixed(1) + 'km';
    },

    /** 格式化时长 */
    formatDuration(seconds) {
        if (!seconds && seconds !== 0) return '--';
        if (seconds < 60) return '1分钟';
        if (seconds < 3600) return Math.round(seconds / 60) + '分钟';
        const h = Math.floor(seconds / 3600);
        const m = Math.round((seconds % 3600) / 60);
        return h + '小时' + (m > 0 ? m + '分' : '');
    },

    /** 格式化金额 */
    formatPrice(price) {
        if (price == null) return '¥0.00';
        return '¥' + Number(price).toFixed(2);
    },

    /** 格式化时间 */
    formatTime(ts) {
        if (!ts) return '--';
        const d = new Date(typeof ts === 'number' && ts < 1e12 ? ts * 1000 : ts);
        const pad = n => String(n).padStart(2, '0');
        const now = new Date();
        if (d.toDateString() === now.toDateString()) {
            return '今天 ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
        }
        const y = d.getFullYear();
        if (y === now.getFullYear()) {
            return (d.getMonth() + 1) + '/' + d.getDate() + ' ' + pad(d.getHours()) + ':' + pad(d.getMinutes());
        }
        return y + '/' + (d.getMonth() + 1) + '/' + d.getDate();
    },

    /** 生成UUID */
    uuid() {
        return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
            const r = Math.random() * 16 | 0;
            return (c === 'x' ? r : (r & 0x3 | 0x8)).toString(16);
        });
    },

    /** 显示Toast */
    toast(msg, duration = 2000) {
        const el = document.getElementById('toast');
        el.textContent = msg;
        el.classList.add('show');
        clearTimeout(el._timer);
        el._timer = setTimeout(() => el.classList.remove('show'), duration);
    },

    /** 显示加载弹窗 */
    showLoading(msg = '加载中...') {
        let el = document.getElementById('loadingOverlay');
        if (!el) {
            el = document.createElement('div');
            el.id = 'loadingOverlay';
            el.style.cssText = 'position:fixed;top:0;left:0;width:100%;height:100%;background:rgba(0,0,0,0.3);z-index:9999;display:flex;align-items:center;justify-content:center;';
            el.innerHTML = '<div style="background:#fff;padding:24px 32px;border-radius:12px;text-align:center"><div style="width:32px;height:32px;border:3px solid #f0f0f0;border-top-color:#FF7A00;border-radius:50%;margin:0 auto 12px;animation:spin 0.8s linear infinite"></div><span id="loadingText" style="color:#666">加载中...</span></div>';
            document.body.appendChild(el);
            const style = document.createElement('style');
            style.textContent = '@keyframes spin{to{transform:rotate(360deg)}}';
            document.head.appendChild(style);
        }
        el.querySelector('#loadingText').textContent = msg;
        el.style.display = 'flex';
    },

    /** 隐藏加载弹窗 */
    hideLoading() {
        const el = document.getElementById('loadingOverlay');
        if (el) el.style.display = 'none';
    },

    /** 弹窗 */
    openModal(content) {
        document.getElementById('modalContent').innerHTML = content;
        document.getElementById('modalOverlay').classList.add('show');
    },

    /** 关闭弹窗 */
    closeModal() {
        document.getElementById('modalOverlay').classList.remove('show');
    },

    /** 获取GPS定位 */
    getLocation() {
        return new Promise((resolve, reject) => {
            if (!navigator.geolocation) return reject(new Error('浏览器不支持定位'));
            navigator.geolocation.getCurrentPosition(
                pos => resolve({
                    lng: pos.coords.longitude,
                    lat: pos.coords.latitude,
                }),
                err => reject(err),
                { enableHighAccuracy: true, timeout: 10000, maximumAge: 60000 }
            );
        });
    },
};
