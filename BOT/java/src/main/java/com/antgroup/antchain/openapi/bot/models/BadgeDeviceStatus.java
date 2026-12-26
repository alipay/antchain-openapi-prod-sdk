// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeDeviceStatus extends TeaModel {
    // 是否在线
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("online")
    public Boolean online;

    // 电量百分比
    /**
     * <strong>example:</strong>
     * <p>80</p>
     */
    @NameInMap("battery_percentage")
    public String batteryPercentage;

    // 录音状态；示例仅占位，实际值以厂商返回为准
    /**
     * <strong>example:</strong>
     * <p>UNKNOWN</p>
     */
    @NameInMap("record_state")
    public String recordState;

    // 固件版本
    /**
     * <strong>example:</strong>
     * <p>1.0.0</p>
     */
    @NameInMap("firmware_version")
    public String firmwareVersion;

    // 状态检查时间
    /**
     * <strong>example:</strong>
     * <p>2026-01-01T00:00:00Z</p>
     */
    @NameInMap("checked_at")
    public String checkedAt;

    // 状态快照是否过期；刷新失败时为 true
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("stale")
    public Boolean stale;

    public static BadgeDeviceStatus build(java.util.Map<String, ?> map) throws Exception {
        BadgeDeviceStatus self = new BadgeDeviceStatus();
        return TeaModel.build(map, self);
    }

    public BadgeDeviceStatus setOnline(Boolean online) {
        this.online = online;
        return this;
    }
    public Boolean getOnline() {
        return this.online;
    }

    public BadgeDeviceStatus setBatteryPercentage(String batteryPercentage) {
        this.batteryPercentage = batteryPercentage;
        return this;
    }
    public String getBatteryPercentage() {
        return this.batteryPercentage;
    }

    public BadgeDeviceStatus setRecordState(String recordState) {
        this.recordState = recordState;
        return this;
    }
    public String getRecordState() {
        return this.recordState;
    }

    public BadgeDeviceStatus setFirmwareVersion(String firmwareVersion) {
        this.firmwareVersion = firmwareVersion;
        return this;
    }
    public String getFirmwareVersion() {
        return this.firmwareVersion;
    }

    public BadgeDeviceStatus setCheckedAt(String checkedAt) {
        this.checkedAt = checkedAt;
        return this;
    }
    public String getCheckedAt() {
        return this.checkedAt;
    }

    public BadgeDeviceStatus setStale(Boolean stale) {
        this.stale = stale;
        return this;
    }
    public Boolean getStale() {
        return this.stale;
    }

}
