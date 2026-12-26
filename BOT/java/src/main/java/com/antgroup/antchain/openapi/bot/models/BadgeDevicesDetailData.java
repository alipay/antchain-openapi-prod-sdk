// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeDevicesDetailData extends TeaModel {
    // 可信设备 ID
    /**
     * <strong>example:</strong>
     * <p>device_001</p>
     */
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 可信产品 Key
    /**
     * <strong>example:</strong>
     * <p>product_001</p>
     */
    @NameInMap("trust_product_key")
    @Validation(required = true)
    public String trustProductKey;

    // 设备名称（SN）
    /**
     * <strong>example:</strong>
     * <p>SN001</p>
     */
    @NameInMap("device_name")
    @Validation(required = true)
    public String deviceName;

    // 目标客户租户 ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 员工 ID；预览隐藏
    /**
     * <strong>example:</strong>
     * <p>user_001</p>
     */
    @NameInMap("employee_id")
    public String employeeId;

    // 分配版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("assignment_version")
    @Validation(required = true)
    public String assignmentVersion;

    // 佩戴版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("wear_version")
    @Validation(required = true)
    public String wearVersion;

    // 佩戴状态：BOUND 或 UNBOUND
    /**
     * <strong>example:</strong>
     * <p>BOUND</p>
     */
    @NameInMap("wear_status")
    @Validation(required = true)
    public String wearStatus;

    // 是否禁用
    /**
     * <strong>example:</strong>
     * <p>false</p>
     */
    @NameInMap("disabled")
    @Validation(required = true)
    public Boolean disabled;

    // 更新时间
    /**
     * <strong>example:</strong>
     * <p>2026-01-01T00:00:00Z</p>
     */
    @NameInMap("updated_at")
    @Validation(required = true)
    public String updatedAt;

    // 设备状态快照；预览隐藏，非预览可能为空
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("device_status")
    public BadgeDeviceStatus deviceStatus;

    public static BadgeDevicesDetailData build(java.util.Map<String, ?> map) throws Exception {
        BadgeDevicesDetailData self = new BadgeDevicesDetailData();
        return TeaModel.build(map, self);
    }

    public BadgeDevicesDetailData setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BadgeDevicesDetailData setTrustProductKey(String trustProductKey) {
        this.trustProductKey = trustProductKey;
        return this;
    }
    public String getTrustProductKey() {
        return this.trustProductKey;
    }

    public BadgeDevicesDetailData setDeviceName(String deviceName) {
        this.deviceName = deviceName;
        return this;
    }
    public String getDeviceName() {
        return this.deviceName;
    }

    public BadgeDevicesDetailData setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeDevicesDetailData setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeDevicesDetailData setAssignmentVersion(String assignmentVersion) {
        this.assignmentVersion = assignmentVersion;
        return this;
    }
    public String getAssignmentVersion() {
        return this.assignmentVersion;
    }

    public BadgeDevicesDetailData setWearVersion(String wearVersion) {
        this.wearVersion = wearVersion;
        return this;
    }
    public String getWearVersion() {
        return this.wearVersion;
    }

    public BadgeDevicesDetailData setWearStatus(String wearStatus) {
        this.wearStatus = wearStatus;
        return this;
    }
    public String getWearStatus() {
        return this.wearStatus;
    }

    public BadgeDevicesDetailData setDisabled(Boolean disabled) {
        this.disabled = disabled;
        return this;
    }
    public Boolean getDisabled() {
        return this.disabled;
    }

    public BadgeDevicesDetailData setUpdatedAt(String updatedAt) {
        this.updatedAt = updatedAt;
        return this;
    }
    public String getUpdatedAt() {
        return this.updatedAt;
    }

    public BadgeDevicesDetailData setDeviceStatus(BadgeDeviceStatus deviceStatus) {
        this.deviceStatus = deviceStatus;
        return this;
    }
    public BadgeDeviceStatus getDeviceStatus() {
        return this.deviceStatus;
    }

}
