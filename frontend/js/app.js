/**
 * 滴滴出行乘客端 - 核心应用逻辑
 * 对标滴滴打车页面：首页叫车 → 等待接驾 → 司机已接单 → 行程中 → 支付评价
 */
const App = {
    /** 全局状态 */
    state: {
        token: null,
        user: null,
        userId: null,
        currentPage: 'login',
        carType: 1,
        carTypeName: '快车',
        cartId: 1,
        // 地址
        pickup: { address: '', lng: 0, lat: 0 },
        dropoff: { address: '', lng: 0, lat: 0 },
        // 当前订单
        currentOrder: null,
        orderNo: null,
        driverId: null,
        driverInfo: null,
        // 路线
        route: null,
        // 定时器
        timers: {},
        // 价格
        estimatePrice: 0,
        // 评分
        rating: 5,
        // 历史订单页码
        orderPage: 1,
    },

    /** ========== 初始化 ========== */
    async init() {
        // 恢复登录状态
        const saved = localStorage.getItem('taxi_user');
        if (saved) {
            try {
                const data = JSON.parse(saved);
                this.state.token = data.token;
                this.state.user = data.user;
                this.state.userId = data.user_id;
                this.showPage('home');
            } catch (e) {
                localStorage.removeItem('taxi_user');
            }
        }

        // 初始化高德地图 — 移到 showPage('home') 中懒加载，避免在隐藏容器中初始化

        // 评分星星事件
        this.initRatingStars();

        // 默认显示登录页
        if (!this.state.token) {
            this.showPage('login');
        }
    },

    /** ========== 页面切换 ========== */
    showPage(page) {
        // 隐藏所有页面
        document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));

        // 显示目标页
        const target = document.getElementById('page-' + page);
        if (target) {
            target.classList.add('active');
            this.state.currentPage = page;
        }

        // 控制底部导航
        const tabBar = document.getElementById('tabBar');
        const mainPages = ['login', 'waiting', 'matched', 'trip', 'pay'];
        tabBar.style.display = mainPages.includes(page) ? 'none' : 'flex';

        // 更新 Tab 选中状态
        document.querySelectorAll('.tab-item').forEach(t => {
            t.classList.toggle('active', t.dataset.page === page);
        });

        // 页面进入逻辑
        switch (page) {
            case 'home':
                this.initHomePage();
                break;
            case 'orders':
                this.loadOrders();
                break;
            case 'profile':
                this.loadProfile();
                break;
        }

        // 切换到对应地图 — 确保页面可见后再初始化避免 0 尺寸
        const mapPages = { home: 'homeMap', waiting: 'waitingMap', matched: 'matchedMap', trip: 'tripMap' };
        if (mapPages[page]) {
            const m = MapMgr.init(mapPages[page]);
            // 强制 resize 确保渲染正确
            setTimeout(() => m && m.resize(), 100);
        }

        // 滚动到顶部
        target && target.scrollTo(0, 0);
    },

    /** 切换 Tab */
    switchTab(page) {
        this.showPage(page);
    },

    /** ========== 登录 ========== */
    loginMode: 'code', // 'code' | 'pwd'

    /** 切换登录方式 */
    switchLoginMode(mode) {
        this.loginMode = mode;
        document.querySelectorAll('.ltab').forEach(t => t.classList.toggle('active', t.dataset.mode === mode));
        document.getElementById('codeGroup').style.display = mode === 'code' ? 'flex' : 'none';
        document.getElementById('pwdGroup').style.display = mode === 'pwd' ? 'flex' : 'none';
    },

    sendSms() {
        const phone = document.getElementById('loginPhone').value.trim();
        if (!/^1\d{10}$/.test(phone)) return Utils.toast('请输入正确的手机号');

        const btn = document.getElementById('btnSendSms');
        let sec = 60;
        btn.disabled = true;
        btn.textContent = sec + 's';

        API.sendSms(phone).then(() => {
            Utils.toast('验证码已发送');
        }).catch(e => {
            Utils.toast(e.message);
            btn.disabled = false;
            btn.textContent = '获取验证码';
            return;
        });

        this.state.timers.sms = setInterval(() => {
            sec--;
            btn.textContent = sec + 's';
            if (sec <= 0) {
                clearInterval(this.state.timers.sms);
                btn.disabled = false;
                btn.textContent = '获取验证码';
            }
        }, 1000);
    },

    async login() {
        const phone = document.getElementById('loginPhone').value.trim();
        const agree = document.getElementById('agreeCheck').checked;

        if (!/^1\d{10}$/.test(phone)) return Utils.toast('请输入正确的手机号');
        if (!agree) return Utils.toast('请阅读并同意用户协议');

        let password = '', code = '', loginType;

        if (this.loginMode === 'pwd') {
            password = document.getElementById('loginPwd').value.trim();
            if (!password) return Utils.toast('请输入密码');
            loginType = 1; // 密码登录
        } else {
            code = document.getElementById('loginCode').value.trim();
            if (!code || code.length < 4) return Utils.toast('请输入验证码');
            loginType = 2; // 验证码登录
        }

        Utils.showLoading('登录中...');
        try {
            const res = await API.login(phone, password, code, loginType);
            this.state.token = res.token || res.Token;
            this.state.user = res.user || res.User;
            this.state.userId = res.user_id || res.UserId || (res.user && res.user.id) || (res.User && res.User.Id);

            localStorage.setItem('taxi_user', JSON.stringify({
                token: this.state.token,
                user: this.state.user,
                user_id: this.state.userId,
            }));

            Utils.hideLoading();
            Utils.toast('登录成功');
            this.showPage('home');
        } catch (e) {
            Utils.hideLoading();
            Utils.toast(e.message);
        }
    },

    logout() {
        localStorage.removeItem('taxi_user');
        this.state.token = null;
        this.state.user = null;
        this.state.userId = null;
        this.stopAllTimers();
        this.showPage('login');
    },

    /** ========== 主页 ========== */
    async initHomePage() {
        // 地图定位
        MapMgr.setActive('homeMap');
        const pos = await MapMgr.locateSelf();
        if (pos) {
            const addr = await MapMgr.reGeocode(pos.lng, pos.lat).catch(() => '');
            this.state.pickup = { address: addr, lng: pos.lng, lat: pos.lat };
            document.getElementById('pickupInput').value = addr;
        }

        // 城市名
        if (this.state.pickup.address) {
            const city = this.state.pickup.address.replace(/市.*/, '市') || '北京';
            document.getElementById('homeCity').textContent = city;
        }

        // 加载推荐
        if (this.state.userId) {
            this.loadRecommendations();
        }

        // 检查进行中订单
        this.checkOngoingOrder();

        // 绑定地址输入事件
        this.bindAddressEvents();
    },

    bindAddressEvents() {
        const pickupInput = document.getElementById('pickupInput');
        const dropoffInput = document.getElementById('dropoffInput');

        // 点击上车点 → 搜索
        pickupInput.addEventListener('click', () => this.openAddressSearch('pickup'));
        dropoffInput.addEventListener('focus', () => this.openAddressSearch('dropoff'));
        dropoffInput.addEventListener('click', () => this.openAddressSearch('dropoff'));
    },

    /** 地址搜索弹窗 */
    openAddressSearch(type) {
        const overlay = document.createElement('div');
        overlay.className = 'search-overlay show';
        overlay.innerHTML = `
            <div class="search-header">
                <div class="search-input-wrap">
                    <span style="margin-right:8px">🔍</span>
                    <input type="text" id="searchAddrInput" placeholder="${type === 'pickup' ? '搜索上车地点' : '搜索目的地'}" autofocus>
                </div>
                <button class="search-cancel" id="searchCancelBtn">取消</button>
            </div>
            <div class="search-results" id="searchResults">
                <div class="empty-state">输入关键词搜索地点</div>
            </div>
        `;
        document.getElementById('page-home').appendChild(overlay);

        const input = document.getElementById('searchAddrInput');
        const results = document.getElementById('searchResults');

        let searchTimer = null;
        input.addEventListener('input', () => {
            clearTimeout(searchTimer);
            const kw = input.value.trim();
            if (!kw) { results.innerHTML = '<div class="empty-state">输入关键词搜索地点</div>'; return; }
            searchTimer = setTimeout(() => {
                MapMgr.autoComplete(kw, tips => {
                    if (!tips.length) {
                        results.innerHTML = '<div class="empty-state">未找到相关地点</div>';
                        return;
                    }
                    results.innerHTML = tips.map(t => `
                        <div class="search-item" onclick="App.selectAddress('${type}', '${t.name.replace(/'/g, "\\'")}', ${t.location.lng}, ${t.location.lat})">
                            <div class="s-title">${t.name}</div>
                            <div class="s-addr">${t.district || ''}${t.address || ''}</div>
                        </div>
                    `).join('');
                });
            }, 300);
        });

        document.getElementById('searchCancelBtn').onclick = () => {
            overlay.remove();
            this.updateHomeUI();
        };
    },

    /** 选择地址 */
    async selectAddress(type, name, lng, lat) {
        // 移除搜索弹窗
        const overlay = document.querySelector('.search-overlay');
        if (overlay) overlay.remove();

        if (type === 'pickup') {
            this.state.pickup = { address: name, lng, lat };
            document.getElementById('pickupInput').value = name;
            MapMgr.setActive('homeMap');
            MapMgr.clearOverlays();
            MapMgr.setCenter(lng, lat);
            MapMgr.addMarker(lng, lat, 'pickup', name);
        } else {
            this.state.dropoff = { address: name, lng, lat };
            document.getElementById('dropoffInput').value = name;
        }

        this.updateHomeUI();
    },

    /** 清除上车点 */
    clearPickup() {
        this.state.pickup = { address: '', lng: 0, lat: 0 };
        document.getElementById('pickupInput').value = '';
        this.updateHomeUI();
    },

    /** 清除下车点 */
    clearDropoff() {
        this.state.dropoff = { address: '', lng: 0, lat: 0 };
        document.getElementById('dropoffInput').value = '';
        document.getElementById('estimateArea').style.display = 'none';
        this.updateHomeUI();
    },

    /** 交换起终点 */
    swapAddress() {
        const tmp = this.state.pickup;
        this.state.pickup = this.state.dropoff;
        this.state.dropoff = tmp;
        document.getElementById('pickupInput').value = this.state.pickup.address || '';
        document.getElementById('dropoffInput').value = this.state.dropoff.address || '';
        this.updateHomeUI();
    },

    /** 快速目的地 */
    quickDest(name, lat, lng) {
        this.selectAddress('dropoff', name, lng, lat);
    },

    /** 选择车型 */
    selectCarType(el, name, type) {
        document.querySelectorAll('.car-type').forEach(c => c.classList.remove('active'));
        el.classList.add('active');
        this.state.carType = parseInt(type);
        this.state.carTypeName = name;
        document.getElementById('btnCall').textContent = '呼叫' + name;
        this.updateHomeUI();
    },

    /** 更新主页UI状态 */
    updateHomeUI() {
        const hasPickup = !!this.state.pickup.address;
        const hasDropoff = !!this.state.dropoff.address;

        // 清除按钮
        document.querySelector('#pickupRow .addr-clear').style.display = hasPickup ? 'flex' : 'none';
        document.querySelector('#dropoffRow .addr-clear').style.display = hasDropoff ? 'flex' : 'none';

        // 预估价格
        if (hasPickup && hasDropoff) {
            this.calcEstimate();
        }

        // 呼叫按钮状态
        const btnCall = document.getElementById('btnCall');
        btnCall.disabled = !(hasPickup && hasDropoff);
    },

    /** 计算预估价格 */
    async calcEstimate() {
        try {
            const res = await API.estimatePrice(
                this.state.pickup.address,
                this.state.pickup.lng,
                this.state.pickup.lat,
                this.state.dropoff.address
            );

            const area = document.getElementById('estimateArea');
            area.style.display = 'block';

            // 路线规划
            let distance = 0, duration = 0;
            try {
                const route = await MapMgr.drivingRoute(
                    this.state.pickup.lng, this.state.pickup.lat,
                    this.state.dropoff.lng, this.state.dropoff.lat
                );
                distance = route.distance;
                duration = route.time;
            } catch (e) { /* ignore */ }

            // 本地计算价格 (后端预估 + 本地车型系数)
            const carCfg = CONFIG.CAR_TYPES[this.state.carType];
            const basePrice = res.estimate_price || res.EstimatePrice || (distance > 0 ? carCfg.basePrice + distance / 1000 * carCfg.pricePerKm : 15);
            this.state.estimatePrice = basePrice;

            document.getElementById('estDistance').textContent = Utils.formatDistance(distance);
            document.getElementById('estDuration').textContent = Utils.formatDuration(duration);
            document.getElementById('estPriceRow').innerHTML = `
                <span class="est-price">${Utils.formatPrice(basePrice)}</span>
                <span class="est-price-note">${carCfg.name} · 价格参考</span>
            `;

            // 在地图上标记终点并规划路线
            MapMgr.setActive('homeMap');
            MapMgr.clearOverlays();
            MapMgr.addMarker(this.state.pickup.lng, this.state.pickup.lat, 'pickup', '上车点');
            MapMgr.addMarker(this.state.dropoff.lng, this.state.dropoff.lat, 'dropoff', '目的地');
            MapMgr.addMarkersFit([
                { lng: this.state.pickup.lng, lat: this.state.pickup.lat },
                { lng: this.state.dropoff.lng, lat: this.state.dropoff.lat },
            ]);
        } catch (e) {
            console.error('估价失败:', e);
        }
    },

    /** ========== 呼叫车辆 ========== */
    async callTaxi() {
        if (!this.state.pickup.address || !this.state.dropoff.address) {
            return Utils.toast('请选择起终点');
        }

        Utils.showLoading('正在呼叫...');
        try {
            // 先用路线规划获取距离时间
            const route = await MapMgr.drivingRoute(
                this.state.pickup.lng, this.state.pickup.lat,
                this.state.dropoff.lng, this.state.dropoff.lat
            ).catch(() => ({ distance: 0, duration: 0 }));

            this.state.route = route;

            const res = await API.createOrder(
                this.state.userId,
                this.state.cartId,
                this.state.pickup.address,
                this.state.pickup.lng,
                this.state.pickup.lat,
                this.state.dropoff.address,
                this.state.estimatePrice || 15
            );

            this.state.orderNo = res.order_no || res.OrderNo;
            this.state.currentOrder = res;

            Utils.hideLoading();
            this.showPage('waiting');
            this.initWaitingPage();

            // 模拟司机接单 (实际应通过WebSocket或轮询)
            this.simulateDriverMatch();
        } catch (e) {
            Utils.hideLoading();
            Utils.toast('呼叫失败: ' + e.message);
        }
    },

    /** 初始化等待页面 */
    initWaitingPage() {
        MapMgr.setActive('waitingMap');
        MapMgr.clearOverlays();
        MapMgr.setCenter(this.state.pickup.lng, this.state.pickup.lat);
        MapMgr.addMarker(this.state.pickup.lng, this.state.pickup.lat, 'pickup', '上车点');

        document.getElementById('wPickupAddr').textContent = this.state.pickup.address;
        document.getElementById('wDropoffAddr').textContent = this.state.dropoff.address;
        document.getElementById('wEstPrice').textContent = Utils.formatPrice(this.state.estimatePrice);
    },

    /** 模拟司机接单 (实际应轮询后端) */
    simulateDriverMatch() {
        // 3-8秒模拟匹配
        const delay = 3000 + Math.random() * 5000;
        document.getElementById('waitingHint').textContent = '正在为您匹配司机...';

        this.state.timers.match = setTimeout(async () => {
            try {
                // 尝试获取真实司机列表
                let driver = null;
                try {
                    const res = await API.getDriverList(1, 10);
                    const list = res.drivers || res.Drivers || res.data || [];
                    if (list.length > 0) {
                        const d = list[Math.floor(Math.random() * list.length)];
                        driver = {
                            id: d.id || d.ID || d.driver_id,
                            name: d.name || d.Name || d.real_name || '张师傅',
                            phone: d.phone || d.Phone || '138****0000',
                            plateNo: d.plate_no || d.PlateNo || '京A' + String(Math.random()).slice(2, 7),
                            carModel: d.car_model || d.CarModel || '丰田凯美瑞',
                            carColor: d.car_color || d.CarColor || '白色',
                            rating: d.rating || d.Rating || (4.5 + Math.random() * 0.5).toFixed(1),
                            totalOrders: d.total_orders || d.TotalOrders || Math.floor(100 + Math.random() * 2000),
                            lat: this.state.pickup.lat + (Math.random() - 0.5) * 0.01,
                            lng: this.state.pickup.lng + (Math.random() - 0.5) * 0.01,
                        };
                    }
                } catch (e) { /* ignore */ }

                // 降级使用模拟数据
                if (!driver) {
                    driver = {
                        id: 1001,
                        name: '李师傅',
                        phone: '138****5678',
                        plateNo: '京A' + String(Math.floor(Math.random() * 90000 + 10000)),
                        carModel: '丰田卡罗拉',
                        carColor: '白色',
                        rating: '4.8',
                        totalOrders: 1236,
                        lat: this.state.pickup.lat + 0.002,
                        lng: this.state.pickup.lng + 0.003,
                    };
                }

                this.state.driverId = driver.id;
                this.state.driverInfo = driver;

                // 切换到司机已接单页
                this.showPage('matched');
                this.initMatchedPage(driver);
            } catch (e) {
                Utils.toast('匹配失败，请重试');
                this.showPage('home');
            }
        }, delay);
    },

    /** 初始化司机已接单页面 */
    initMatchedPage(driver) {
        MapMgr.setActive('matchedMap');
        MapMgr.clearOverlays();
        MapMgr.setCenter(this.state.pickup.lng, this.state.pickup.lat);
        MapMgr.addMarker(this.state.pickup.lng, this.state.pickup.lat, 'pickup', '上车点');
        MapMgr.addMarker(driver.lng, driver.lat, 'car', driver.plateNo);

        document.getElementById('dName').textContent = driver.name;
        document.getElementById('dRating').textContent = driver.rating;
        document.getElementById('dOrders').textContent = driver.totalOrders;
        document.getElementById('dPlate').textContent = driver.plateNo;
        document.getElementById('dColor').textContent = driver.carColor;
        document.getElementById('dModel').textContent = driver.carModel;
        document.getElementById('dEta').textContent = '约3分钟';

        // 模拟司机到达后开始行程
        this.state.timers.arrive = setTimeout(() => {
            this.startTrip(driver);
        }, 8000);
    },

    /** 开始行程 */
    startTrip(driver) {
        this.showPage('trip');
        this.initTripPage(driver);

        // 更新订单状态
        this.state.currentOrder = { ...this.state.currentOrder, status: 2, driver };

        // 行程模拟
        this.simulateTripProgress(driver);
    },

    /** 初始化行程页面 */
    initTripPage(driver) {
        MapMgr.setActive('tripMap');
        MapMgr.clearOverlays();
        MapMgr.setCenter(this.state.pickup.lng, this.state.pickup.lat, 14);

        // 规划路线
        MapMgr.drivingRoute(
            this.state.pickup.lng, this.state.pickup.lat,
            this.state.dropoff.lng, this.state.dropoff.lat
        ).then(route => {
            this.state.route = route;
            document.getElementById('tripRouteInfo').textContent =
                Utils.formatDistance(route.distance) + ' · 约' + Utils.formatDuration(route.duration);
            document.getElementById('tripEta').textContent = Utils.formatDuration(route.duration);
            document.getElementById('tripFee').textContent = Utils.formatPrice(this.state.estimatePrice);
        }).catch(() => {});

        // 司机位置标记
        if (driver) {
            MapMgr.addMarker(driver.lng, driver.lat, 'car', driver.plateNo);
        }
    },

    /** 模拟行程进度 */
    simulateTripProgress(driver) {
        if (!this.state.route) return;

        const steps = 20;
        const pickup = { lng: this.state.pickup.lng, lat: this.state.pickup.lat };
        const dropoff = { lng: this.state.dropoff.lng, lat: this.state.dropoff.lat };
        let step = 0;

        this.state.timers.trip = setInterval(() => {
            step++;
            if (step >= steps) {
                clearInterval(this.state.timers.trip);
                this.endTrip();
                return;
            }

            const progress = step / steps;
            const lng = pickup.lng + (dropoff.lng - pickup.lng) * progress;
            const lat = pickup.lat + (dropoff.lat - pickup.lat) * progress;

            // 更新司机位置
            MapMgr.setActive('tripMap');
            MapMgr.clearOverlays();
            MapMgr.addMarker(lng, lat, 'car', driver.plateNo);

            // 更新剩余时间
            if (this.state.route) {
                const remaining = Math.round(this.state.route.duration * (1 - progress));
                document.getElementById('tripEta').textContent = Utils.formatDuration(Math.max(remaining, 60));
            }
        }, 2000);
    },

    /** 结束行程 */
    endTrip() {
        clearInterval(this.state.timers.trip);
        this.stopAllTimers();
        this.showPage('pay');
        this.initPayPage();
    },

    /** 初始化支付页面 */
    initPayPage() {
        const price = this.state.estimatePrice;
        document.getElementById('payAmount').textContent = Utils.formatPrice(price);
        document.getElementById('paySummary').textContent =
            this.state.pickup.address.split('市').pop() + ' → ' + this.state.dropoff.address.split('市').pop();
        document.getElementById('payMileage').textContent = Utils.formatPrice(price * 0.6);
        document.getElementById('payDuration').textContent = Utils.formatPrice(price * 0.4);
        document.getElementById('payCoupon').textContent = '-¥0.00';

        // 重置评分
        this.state.rating = 5;
        document.querySelectorAll('#ratingStars span').forEach((s, i) => {
            s.textContent = i < 5 ? '★' : '☆';
            s.classList.add('active');
        });
    },

    /** 初始化评分星星 */
    initRatingStars() {
        const stars = document.querySelectorAll('#ratingStars span');
        stars.forEach((s, i) => {
            s.onclick = () => {
                this.state.rating = i + 1;
                stars.forEach((ss, idx) => {
                    ss.textContent = idx <= i ? '★' : '☆';
                    ss.classList.toggle('active', idx <= i);
                });
            };
            s.onmouseenter = () => {
                stars.forEach((ss, idx) => {
                    ss.textContent = idx <= i ? '★' : '☆';
                });
            };
        });
        document.getElementById('ratingStars').onmouseleave = () => {
            stars.forEach((ss, idx) => {
                ss.textContent = idx < this.state.rating ? '★' : '☆';
            });
        };
    },

    /** 提交支付和评价 */
    async submitPay() {
        const tags = [];
        document.querySelectorAll('#ratingTags .tag.active').forEach(t => tags.push(t.textContent));

        Utils.showLoading('支付中...');
        try {
            // 提交评价
            if (this.state.driverId && this.state.orderNo) {
                const commentContent = document.getElementById('commentInput').value.trim();
                try {
                    await API.createComment(
                        this.state.currentOrder?.id || this.state.currentOrder?.ID || 0,
                        this.state.orderNo,
                        this.state.userId,
                        this.state.driverId,
                        1, // 乘客评价司机
                        this.state.rating,
                        commentContent,
                        tags.join(',')
                    );
                } catch (e) { console.error('评价提交失败:', e); }
            }

            Utils.hideLoading();
            Utils.toast('支付成功！感谢您的乘坐');

            // 重置状态
            this.state.currentOrder = null;
            this.state.orderNo = null;
            this.state.driverInfo = null;
            this.state.driverId = null;
            this.state.route = null;

            // 返回主页
            setTimeout(() => this.showPage('home'), 1500);
        } catch (e) {
            Utils.hideLoading();
            Utils.toast('支付失败: ' + e.message);
        }
    },

    /** ========== 取消操作 ========== */

    /** 取消等待接驾 */
    async cancelWaiting() {
        if (!this.state.orderNo) {
            this.stopAllTimers();
            this.showPage('home');
            return;
        }

        Utils.showLoading('取消中...');
        try {
            await API.cancelOrderV2(this.state.orderNo, 6, '乘客取消');
            Utils.hideLoading();
            Utils.toast('已取消叫车');
            this.stopAllTimers();
            this.state.orderNo = null;
            this.showPage('home');
        } catch (e) {
            Utils.hideLoading();
            // 降级使用旧接口
            try {
                await API.cancelOrder(this.state.orderNo);
                Utils.toast('已取消叫车');
                this.stopAllTimers();
                this.state.orderNo = null;
                this.showPage('home');
            } catch (e2) {
                Utils.toast('取消失败: ' + e2.message);
            }
        }
    },

    /** 取消订单 (已匹配后) */
    cancelOrder() {
        this.cancelWaiting();
    },

    /** ========== 安全功能 ========== */

    /** 行程分享 */
    async shareTrip() {
        if (!this.state.orderNo) return Utils.toast('暂无进行中的行程');
        try {
            await API.shareTrip(this.state.userId, this.state.orderNo);
            Utils.toast('行程已分享，亲友可查看您的实时位置');
        } catch (e) {
            Utils.toast('分享失败: ' + e.message);
        }
    },

    /** 一键报警/紧急求助 */
    async emergency() {
        if (!confirm('确认发起紧急求助？系统将通知紧急联系人并上报位置')) return;
        try {
            await API.emergency(this.state.userId, this.state.orderNo || '', 2, this.state.pickup.lat, this.state.pickup.lng);
            Utils.toast('紧急求助已发送，请保持冷静');
        } catch (e) {
            Utils.toast('求助失败: ' + e.message);
        }
    },

    /** 联系司机 */
    callDriver() {
        if (this.state.driverInfo?.phone) {
            window.location.href = 'tel:' + this.state.driverInfo.phone;
        } else {
            Utils.toast('暂无法获取司机电话');
        }
    },

    /** ========== 检查进行中订单 ========== */
    async checkOngoingOrder() {
        if (!this.state.token) return;
        try {
            const res = await API.getOngoingOrders();
            const orders = res.orders || res.Orders || res.data || [];
            if (orders.length > 0) {
                const order = orders[0];
                this.state.orderNo = order.order_no || order.OrderNo;
                this.state.currentOrder = order;
                this.state.driverId = order.driver_id || order.DriverId;
                this.state.driverInfo = order.driver || order.Driver;

                // 根据状态跳转
                const status = order.status || order.Status;
                if (status === 1) {
                    this.showPage('matched');
                    this.initMatchedPage(this.state.driverInfo || {});
                } else if (status === 2) {
                    this.showPage('trip');
                    this.initTripPage(this.state.driverInfo || {});
                }
            }
        } catch (e) { /* ignore */ }
    },

    /** ========== 订单列表 ========== */

    /** 加载历史订单 */
    async loadOrders() {
        const list = document.getElementById('orderList');
        list.innerHTML = '<div class="empty-state">加载中...</div>';

        try {
            const res = await API.getHistoryOrders(1, 50);
            const orders = res.orders || res.Orders || res.data || [];
            if (!orders.length) {
                list.innerHTML = '<div class="empty-state">暂无订单记录</div>';
                return;
            }
            list.innerHTML = orders.map(o => this.renderOrderItem(o)).join('');
        } catch (e) {
            list.innerHTML = '<div class="empty-state">加载失败: ' + e.message + '</div>';
        }
    },

    /** 渲染订单项 */
    renderOrderItem(order) {
        const status = order.status || order.Status || 3;
        const st = CONFIG.ORDER_STATUS[status] || { label: '未知', cls: 's3' };
        const time = order.created_at || order.CreatedAt || order.create_time;
        const price = order.actual_amount || order.ActualAmount || order.estimate_price || order.EstimatePrice || 0;
        const start = order.start_address || order.StartAddress || order.status_address || '--';
        const end = order.end_address || order.EndAddress || '--';

        return `
            <div class="order-item">
                <div class="oi-header">
                    <span class="oi-status ${st.cls}">${st.label}</span>
                    <span class="oi-time">${Utils.formatTime(time)}</span>
                </div>
                <div class="oi-route">${start} <span>→</span> ${end}</div>
                <div class="oi-footer">
                    <span>${order.order_no || order.OrderNo || '--'}</span>
                    <span class="oi-price">${Utils.formatPrice(price)}</span>
                </div>
            </div>
        `;
    },

    /** 切换订单Tab */
    switchOrderTab(el, tab) {
        document.querySelectorAll('.otab').forEach(t => t.classList.remove('active'));
        el.classList.add('active');
        this.loadOrders(); // 简化处理，后续可加过滤
    },

    /** ========== 个人中心 ========== */
    loadProfile() {
        if (this.state.user) {
            const u = this.state.user;
            document.getElementById('profileName').textContent = u.nick_name || u.NickName || u.name || u.Name || '乘客';
            document.getElementById('profilePhone').textContent = u.phone || u.Phone || '--';
        }
    },

    /** ========== 推荐 ========== */
    async loadRecommendations() {
        try {
            const res = await API.getRecommend(this.state.userId);
            const items = res.items || res.Items || res.recommendations || [];
            if (!items.length) return;

            const container = document.getElementById('recommendCards');
            container.innerHTML = '<div style="font-size:13px;font-weight:600;color:#333;margin-bottom:8px">🎯 为你推荐</div>' +
                items.slice(0, 3).map(item => `
                    <div class="rec-card" onclick="App.quickDest('${(item.destination || item.Destination || item.name || '').replace(/'/g, "\\'")}', ${item.lat || item.Lat || 0}, ${item.lng || item.Lng || 0})">
                        <div class="rec-card-icon">📍</div>
                        <div class="rec-card-info">
                            <div class="rec-card-title">${item.destination || item.Destination || item.name || item.title || '推荐目的地'}</div>
                            <div class="rec-card-desc">${item.reason || item.Reason || item.desc || '根据您的出行习惯推荐'}</div>
                        </div>
                    </div>
                `).join('');
        } catch (e) { console.error('推荐加载失败:', e); }
    },

    /** 显示优惠券 */
    async showCoupons() {
        Utils.showLoading('加载优惠券...');
        try {
            const res = await API.getCoupons(this.state.userId);
            const coupons = res.coupons || res.Coupons || res.data || res.records || [];
            Utils.hideLoading();

            let html = '<h4 style="margin-bottom:14px">我的优惠券</h4><div class="coupon-list">';
            if (!coupons.length) {
                html += '<div class="empty-state">暂无可用优惠券</div>';
            } else {
                coupons.forEach(c => {
                    html += `
                        <div class="coupon-item">
                            <div class="coupon-amount"><small>¥</small>${c.value || c.Value || 0}</div>
                            <div class="coupon-detail">
                                <div class="coupon-name">${c.name || c.Name || '优惠券'}</div>
                                <div class="coupon-cond">满${c.min_amount || c.MinAmount || 0}元可用</div>
                                <div class="coupon-expire">有效期至 ${c.expire_time || c.ExpireTime || '--'}</div>
                            </div>
                        </div>
                    `;
                });
            }
            html += '</div>';
            Utils.openModal(html);
        } catch (e) {
            Utils.hideLoading();
            Utils.toast(e.message);
        }
    },

    /** 显示推荐 */
    async showRecommend() {
        Utils.showLoading('生成推荐...');
        try {
            const res = await API.getRecommend(this.state.userId);
            Utils.hideLoading();

            const summary = res.summary || res.Summary || '';
            const items = res.items || res.Items || res.recommendations || res.Recommendations || [];
            const insight = res.user_insight || res.UserInsight || {};

            let html = '<h4 style="margin-bottom:14px">🎯 千人千面出行推荐</h4>';

            if (summary) {
                html += `<div style="padding:12px;background:#FFF7F0;border-radius:8px;margin-bottom:12px;font-size:13px;color:#FF7A00">${summary}</div>`;
            }

            if (items.length) {
                html += '<div style="margin-bottom:8px;font-weight:600">推荐目的地</div>';
                items.forEach(item => {
                    html += `
                        <div class="rec-card" style="cursor:default">
                            <div class="rec-card-icon">📍</div>
                            <div class="rec-card-info">
                                <div class="rec-card-title">${item.destination || item.Destination || item.name || '--'}</div>
                                <div class="rec-card-desc">${item.reason || item.Reason || item.desc || ''}</div>
                            </div>
                        </div>
                    `;
                });
            }

            Utils.openModal(html);
        } catch (e) {
            Utils.hideLoading();
            Utils.toast(e.message);
        }
    },

    /** AI助手 */
    async aiChat() {
        let html = `
            <h4 style="margin-bottom:14px">🤖 AI出行助手</h4>
            <div class="chat-panel">
                <div class="chat-messages" id="chatMessages">
                    <div class="chat-msg bot">你好！我是你的出行助手，有什么可以帮你的？</div>
                </div>
                <div class="chat-input-wrap">
                    <input type="text" id="chatInput" placeholder="输入你的问题...">
                    <button onclick="App.sendChat()">➤</button>
                </div>
            </div>
        `;
        Utils.openModal(html);

        // 绑定回车发送
        setTimeout(() => {
            const input = document.getElementById('chatInput');
            if (input) {
                input.onkeydown = e => { if (e.key === 'Enter') this.sendChat(); };
            }
        }, 100);
    },

    async sendChat() {
        const input = document.getElementById('chatInput');
        const msg = input.value.trim();
        if (!msg) return;

        const container = document.getElementById('chatMessages');
        container.innerHTML += `<div class="chat-msg user">${msg}</div>`;
        input.value = '';
        container.scrollTop = container.scrollHeight;

        try {
            const res = await API.cozeChat(this.state.userId, msg);
            const reply = res.reply || res.Reply || res.answer || res.Answer || '抱歉，我暂时无法回答这个问题';
            container.innerHTML += `<div class="chat-msg bot">${reply}</div>`;
            container.scrollTop = container.scrollHeight;
        } catch (e) {
            container.innerHTML += `<div class="chat-msg bot">网络出小差了，请稍后重试</div>`;
            container.scrollTop = container.scrollHeight;
        }
    },

    /** 实时路况 */
    trafficInfo() {
        if (!this.state.dropoff.lng || !this.state.pickup.lng) {
            return Utils.toast('请先在首页设置起终点');
        }
        this.showPage('home');
        this.calcEstimate();
    },

    /** 积水上报 */
    reportFlooding() {
        const html = `
            <h4 style="margin-bottom:14px">🌊 道路积水上报</h4>
            <p style="font-size:12px;color:#999;margin-bottom:12px">请拍摄积水照片并描述情况，帮助更多人安全出行</p>
            <input type="file" id="floodPhoto" accept="image/*" capture="environment" style="margin-bottom:12px">
            <textarea id="floodDesc" placeholder="描述积水情况（如：水深约20cm）" style="width:100%;height:60px;background:#f5f5f5;border-radius:8px;padding:10px;margin-bottom:12px;resize:none"></textarea>
            <button onclick="App.submitFlooding()" style="width:100%;height:44px;background:#FF7A00;color:#fff;border-radius:22px;font-size:15px;cursor:pointer">提交上报</button>
        `;
        Utils.openModal(html);
    },

    async submitFlooding() {
        const fileInput = document.getElementById('floodPhoto');
        const desc = document.getElementById('floodDesc').value.trim();

        if (!fileInput.files.length) return Utils.toast('请选择照片');

        const formData = new FormData();
        formData.append('user_id', this.state.userId);
        formData.append('description', desc);
        formData.append('longitude', this.state.pickup.lng);
        formData.append('latitude', this.state.pickup.lat);
        formData.append('city', '深圳市');
        formData.append('photo', fileInput.files[0]);

        Utils.showLoading('上报中...');
        try {
            await API.reportFlooding(formData);
            Utils.hideLoading();
            Utils.toast('上报成功，感谢您的贡献！');
            this.closeModal();
        } catch (e) {
            Utils.hideLoading();
            Utils.toast('上报失败: ' + e.message);
        }
    },

    /** ========== 通用方法 ========== */
    closeModal() {
        Utils.closeModal();
    },

    /** 停止所有定时器 */
    stopAllTimers() {
        Object.values(this.state.timers).forEach(t => clearTimeout(t) || clearInterval(t));
        this.state.timers = {};
    },
};

// 页面加载完成启动
window.addEventListener('load', () => App.init());

// 页面卸载时清理
window.addEventListener('beforeunload', () => App.stopAllTimers());
