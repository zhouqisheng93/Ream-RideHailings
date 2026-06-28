/**
 * 滴滴出行乘客端 - 全局配置
 */
const CONFIG = {
    // API 基础路径 (根据部署环境修改)
    API_BASE: 'http://localhost:8000',

    // 高德地图 Key (JS API, 需与Web服务Key区分)
    AMAP_KEY: '7fa50a37a4cb74a8700eb4d9d061ce1e',

    // 车型映射
    CAR_TYPES: {
        1: { name: '快车', icon: '🚗', desc: '经济实惠', pricePerKm: 1.8, basePrice: 8 },
        2: { name: '出租车', icon: '🚕', desc: '招手即停', pricePerKm: 2.0, basePrice: 10 },
        3: { name: '优享', icon: '🚙', desc: '品质出行', pricePerKm: 2.8, basePrice: 12 },
        4: { name: '拼车', icon: '🚌', desc: '绿色共享', pricePerKm: 1.2, basePrice: 5 },
    },

    // 订单状态映射
    ORDER_STATUS: {
        1: { label: '等待接驾', cls: 's1' },
        2: { label: '行程中', cls: 's2' },
        3: { label: '已完成', cls: 's3' },
        4: { label: '已取消', cls: 's4' },
    },

    // 快速目的地
    QUICK_DEST: [
        { name: '公司', lat: 39.9087, lng: 116.3975 },
        { name: '家', lat: 39.9151, lng: 116.4039 },
        { name: '火车站', lat: 39.9028, lng: 116.4272 },
        { name: '机场', lat: 40.0799, lng: 116.6031 },
    ],

    // 默认中心点 (北京天安门)
    DEFAULT_CENTER: [116.397428, 39.90923],
    DEFAULT_ZOOM: 15,
};
