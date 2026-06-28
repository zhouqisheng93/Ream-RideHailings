/**
 * 滴滴出行乘客端 - API 层
 * 对接后端 taxi25k 所有乘客相关接口
 */
const API = {
    /** 请求封装 */
    async request(method, path, data = {}, opts = {}) {
        const url = CONFIG.API_BASE + path;
        const headers = { 'Content-Type': 'application/json' };

        // 注入 Token（后端读取 headers['token'] 字段）
        const token = App?.state?.token;
        if (token) headers['token'] = token;

        const options = {
            method,
            headers,
            ...opts,
        };

        if (method === 'POST' || method === 'PUT') {
            options.body = JSON.stringify(data);
        } else if (method === 'GET' && Object.keys(data).length) {
            const qs = Object.entries(data).map(([k, v]) => encodeURIComponent(k) + '=' + encodeURIComponent(v)).join('&');
            options.url = url + '?' + qs;
        }

        try {
            const res = await fetch(options.url || url, options);
            const json = await res.json();
            if (json.code && json.code !== 200 && json.code !== 0) {
                throw new Error(json.msg || json.message || '请求失败');
            }
            return json.data ?? json;
        } catch (e) {
            if (e.message === 'Failed to fetch') {
                throw new Error('网络连接失败，请检查网络');
            }
            throw e;
        }
    },

    get(path, params) { return this.request('GET', path, params); },
    post(path, data) { return this.request('POST', path, data); },
    put(path, data) { return this.request('PUT', path, data); },

    // ==================== 用户 ====================

    /** 发送短信验证码 */
    sendSms(phone) {
        return this.post('/sms', { Phone: phone });
    },

    /** 注册 */
    register(phone, password, code) {
        return this.post('/register', { Phone: phone, Password: password, Code: code });
    },

    /** 登录 (密码登录或验证码登录) */
    login(phone, password = '', code = '', type = 2) {
        return this.post('/login', { Phone: phone, Password: password, Code: code, type });
    },

    /** 更新用户信息 */
    updateUser(data) {
        return this.post('/auth/user/update', data);
    },

    /** 实名注册 */
    realnameRegister(userId, name, idCard) {
        return this.post('/auth/user/realname/register', {
            UserId: userId, IsName: name, IdCard: idCard,
        });
    },

    /** 天气查询 */
    getWeather(city) {
        return this.post('/auth/user/weather', { City: city });
    },

    /** 人员层级查询 (上三级+下三级) */
    getUserHierarchy(userId) {
        return this.post('/auth/user/hierarchy', { user_id: userId });
    },

    /** 人员层级查询V2 (上两级+下两级) */
    getUserHierarchyV2(userId, parentId) {
        return this.post('/auth/user/hierarchy/v2', { user_id: userId, parent_id: parentId });
    },

    // ==================== 订单 ====================

    /** 预估价格 */
    estimatePrice(startAddress, startLng, startLat, endAddress) {
        return this.post('/auth/order/estimate/price', {
            status_address: startAddress,
            start_lng: startLng,
            start_lat: startLat,
            end_address: endAddress,
        });
    },

    /** 创建订单 */
    createOrder(userId, cartId, startAddress, startLng, startLat, endAddress, estimatePrice) {
        return this.post('/auth/order/create/add', {
            user_id: userId,
            cart_id: cartId,
            status_address: startAddress,
            start_lng: startLng,
            start_lat: startLat,
            end_address: endAddress,
            estimate_price: estimatePrice,
        });
    },

    /** 乘客下单 */
    passengerAdd(userId, startAddress, startLng, startLat, distance, duration) {
        return this.post('/auth/order/passenger/add', {
            user_id: userId,
            status_address: startAddress,
            start_lng: startLng,
            start_lat: startLat,
            distance: distance,
            duration: duration,
        });
    },

    /** 获取进行中订单 */
    getOngoingOrders() {
        return this.post('/auth/order/get/ongoing/orders', {});
    },

    /** 取消订单 */
    cancelOrder(orderNo) {
        return this.post('/auth/order/cancel', { order_no: orderNo });
    },

    /** 取消订单V2 (幂等) */
    cancelOrderV2(orderNo, cancelReason, remark = '') {
        return this.put('/auth/api/v1/orders/' + orderNo + '/cancel', {
            order_no: orderNo,
            idempotency_key: Utils.uuid(),
            cancel_reason: cancelReason,
            remark: remark,
        });
    },

    /** 获取订单详情 */
    getOrderDetail(orderNo) {
        return this.post('/auth/order/get/detail', { order_no: orderNo });
    },

    /** 获取历史订单 */
    getHistoryOrders(page, pageSize) {
        return this.post('/auth/order/get/history', { page, page_size: pageSize });
    },

    /** 订单搜索 */
    searchOrders(params) {
        return this.get('/auth/api/v1/orders', params);
    },

    /** 行程发布 (顺风车) */
    tripPublish(userId, startAddr, endAddr, departureTime, specialNeeds = '') {
        return this.post('/auth/order/TripPublish', {
            user_id: userId,
            start_address: startAddr,
            end_address: endAddr,
            departure_time: departureTime,
            special_needs: specialNeeds,
        });
    },

    // ==================== 司机 ====================

    /** 司机列表 (分页) */
    getDriverList(page, pageSize) {
        return this.post('/auth/driver/list', { page, page_size: pageSize });
    },

    /** 获取司机最新位置 */
    getDriverLocation(driverId) {
        return this.get('/auth/api/v1/tracking/location', { driver_id: driverId });
    },

    // ==================== 优惠券 ====================

    /** 查询可用优惠券 */
    getCoupons(userId) {
        return this.post('/coupon/display', { user_id: userId });
    },

    /** 优惠券校验与试算 */
    validateCoupon(userId, couponRecordId, orderAmount, startCity, endCity, carType) {
        return this.post('/coupon/validate', {
            user_id: userId,
            coupon_record_id: couponRecordId,
            order_amount: orderAmount,
            start_city: startCity,
            end_city: endCity,
            car_type: carType,
        });
    },

    // ==================== 评价 ====================

    /** 创建评价 */
    createComment(orderId, orderNo, userId, driverId, role, score, content, tags) {
        return this.post('/auth/order/comment/create', {
            order_id: orderId,
            order_no: orderNo,
            user_id: userId,
            driver_id: driverId,
            role, score, content, tags,
        });
    },

    /** 查询评价列表 */
    getComments(params = {}) {
        return this.post('/auth/order/comment/list', params);
    },

    // ==================== 安全 ====================

    /** 紧急救援/一键报警 */
    emergency(userId, orderNo, emergencyType, lat, lng) {
        return this.post('/auth/user/safety/emergency', {
            user_id: userId,
            order_no: orderNo,
            emergency_type: emergencyType,
            latitude: lat,
            longitude: lng,
        });
    },

    /** 行程分享 */
    shareTrip(userId, orderNo) {
        return this.post('/auth/user/safety/share/trip', {
            user_id: userId,
            order_no: orderNo,
        });
    },

    // ==================== AI/智能功能 ====================

    /** 千人千面个性化推荐 */
    getRecommend(userId) {
        return this.post('/auth/user/recommend', { user_id: userId });
    },

    /** AI雨天出行推荐 */
    rainAdaption(city, lng, lat) {
        return this.post('/auth/user/rain_adaption', { city, longitude: lng, latitude: lat });
    },

    /** 避雨上车点推荐 */
    rainShelterPickup(userId, lng, lat, city) {
        return this.post('/auth/user/rain_shelter_pickup', {
            user_id: userId, longitude: lng, latitude: lat, city,
        });
    },

    /** 动态路线/交通提醒 */
    trafficNotification(userId, orderId, driverId, lng, lat, city, action, routeId = 0) {
        return this.post('/auth/user/push_traffic_notification', {
            user_id: userId, order_id: orderId, driver_id: driverId,
            longitude: lng, latitude: lat, city, action, route_id: routeId,
        });
    },

    /** Coze AI对话 */
    cozeChat(userId, message) {
        return this.post('/auth/user/coze/chat', { user_id: userId, message });
    },

    /** Coze AI历史 */
    cozeHistory(userId) {
        return this.post('/auth/user/coze/history', { user_id: userId });
    },

    // ==================== 积水上报 ====================

    /** 道路积水上报 */
    reportFlooding(formData) {
        // formData is a FormData object
        return this.request('POST', '/auth/user/report_flooding', formData, {
            headers: {}, // let browser set multipart boundary
            body: formData,
        });
    },
};
