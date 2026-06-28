/**
 * 滴滴出行乘客端 - 高德地图管理
 */
const MapMgr = {
    /** 所有地图实例 */
    maps: {},
    /** 当前激活地图 */
    active: null,

    /** 初始化地图 */
    init(containerId) {
        if (this.maps[containerId]) {
            this.active = this.maps[containerId];
            return this.active;
        }
        const map = new AMap.Map(containerId, {
            zoom: CONFIG.DEFAULT_ZOOM,
            center: CONFIG.DEFAULT_CENTER,
            resizeEnable: true,
            mapStyle: 'amap://styles/light',
            features: ['bg', 'road', 'building', 'point'],
        });

        // 添加比例尺
        map.addControl(new AMap.Scale());

        this.maps[containerId] = map;
        this.active = map;
        return map;
    },

    /** 销毁地图 */
    destroy(containerId) {
        if (this.maps[containerId]) {
            this.maps[containerId].destroy();
            delete this.maps[containerId];
        }
    },

    /** 获取当前地图 */
    get() { return this.active; },

    /** 设置地图为当前活动 */
    setActive(containerId) {
        if (this.maps[containerId]) {
            this.active = this.maps[containerId];
        }
    },

    /** 定位到当前位置 */
    async locateSelf() {
        try {
            const pos = await Utils.getLocation();
            this.setCenter(pos.lng, pos.lat);
            this.addMarker(pos.lng, pos.lat, 'pickup', '我的位置');
            return pos;
        } catch {
            Utils.toast('无法获取位置，使用默认位置');
            return null;
        }
    },

    /** 设置地图中心 */
    setCenter(lng, lat, zoom) {
        if (!this.active) return;
        this.active.setZoomAndCenter(zoom || 16, [lng, lat]);
    },

    /** 添加标记 */
    addMarker(lng, lat, type = 'pickup', title = '') {
        if (!this.active) return null;
        let iconStyle;
        if (type === 'pickup') {
            iconStyle = {
                content: '<div style="width:14px;height:14px;background:#4CAF50;border:2px solid #fff;border-radius:50%;box-shadow:0 2px 8px rgba(76,175,80,0.4)" title="' + title + '"></div>',
                offset: new AMap.Pixel(-7, -7),
            };
        } else if (type === 'dropoff') {
            iconStyle = {
                content: '<div style="width:14px;height:14px;background:#F44336;border:2px solid #fff;border-radius:50%;box-shadow:0 2px 8px rgba(244,67,54,0.4)" title="' + title + '"></div>',
                offset: new AMap.Pixel(-7, -7),
            };
        } else if (type === 'car') {
            iconStyle = {
                content: '<div style="font-size:32px" title="' + title + '">🚕</div>',
                offset: new AMap.Pixel(-16, -16),
                angle: 0,
            };
        }
        const marker = new AMap.Marker({
            position: [lng, lat],
            ...iconStyle,
        });
        this.active.add(marker);
        return marker;
    },

    /** 添加多个标记并调整视野 */
    addMarkersFit(points) {
        if (!this.active || !points.length) return;
        const bounds = [];
        points.forEach(p => {
            bounds.push([p.lng, p.lat]);
        });
        this.active.setFitView(bounds, false, [60, 60, 60, 200]);
    },

    /** 地理编码 (地址→坐标) */
    geocode(address) {
        return new Promise((resolve, reject) => {
            const geocoder = new AMap.Geocoder({ city: '全国' });
            geocoder.getLocation(address, (status, result) => {
                if (status === 'complete' && result.info === 'OK') {
                    const pos = result.geocodes[0].location;
                    resolve({ lng: pos.lng, lat: pos.lat, address: result.geocodes[0].formattedAddress });
                } else {
                    reject(new Error('地址解析失败'));
                }
            });
        });
    },

    /** 逆地理编码 (坐标→地址) */
    reGeocode(lng, lat) {
        return new Promise((resolve, reject) => {
            const geocoder = new AMap.Geocoder();
            geocoder.getAddress([lng, lat], (status, result) => {
                if (status === 'complete' && result.info === 'OK') {
                    resolve(result.regeocode.formattedAddress);
                } else {
                    reject(new Error('地址解析失败'));
                }
            });
        });
    },

    /** 地址搜索提示 (使用 PlaceSearch 兼容性更好) */
    autoComplete(keyword, callback) {
        try {
            const placeSearch = new AMap.PlaceSearch({
                pageSize: 10,
                pageIndex: 1,
                city: '全国',
            });
            placeSearch.search(keyword, (status, result) => {
                if (status === 'complete' && result.info === 'OK' && result.poiList) {
                    const tips = result.poiList.pois.map(poi => ({
                        name: poi.name,
                        district: poi.district || '',
                        address: poi.address || '',
                        location: poi.location,
                    }));
                    callback(tips);
                } else {
                    callback([]);
                }
            });
        } catch (e) {
            console.error('地址搜索失败:', e);
            callback([]);
        }
    },

    /** 路线规划 (驾车) */
    drivingRoute(originLng, originLat, destLng, destLat) {
        return new Promise((resolve, reject) => {
            const driving = new AMap.Driving({
                policy: AMap.DrivingPolicy.LEAST_TIME,
                map: this.active,
                autoFitView: true,
            });
            driving.search(
                new AMap.LngLat(originLng, originLat),
                new AMap.LngLat(destLng, destLat),
                (status, result) => {
                    if (status === 'complete') {
                        const route = result.routes[0];
                        resolve({
                            distance: route.distance,
                            duration: route.time,
                            polyline: route.steps.map(s => s.path).flat(),
                            tolls: route.tolls,
                            traffic: route.traffic_lights,
                        });
                    } else {
                        reject(new Error('路线规划失败'));
                    }
                }
            );
        });
    },

    /** 清除地图上的所有覆盖物 */
    clearOverlays() {
        if (!this.active) return;
        this.active.clearMap();
    },
};
