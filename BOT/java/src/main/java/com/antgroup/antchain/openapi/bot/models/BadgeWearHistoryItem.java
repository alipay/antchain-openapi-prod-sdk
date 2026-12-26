// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearHistoryItem extends TeaModel {
    // 可信设备 ID
    /**
     * <strong>example:</strong>
     * <p>device_001</p>
     */
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 目标租户 ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 员工 ID
    /**
     * <strong>example:</strong>
     * <p>employee_001</p>
     */
    @NameInMap("employee_id")
    @Validation(required = true)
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

    // 佩戴开始时间，Unix 毫秒
    /**
     * <strong>example:</strong>
     * <p>1700000000000</p>
     */
    @NameInMap("start_at")
    @Validation(required = true)
    public String startAt;

    // 佩戴结束时间，Unix 毫秒；未结束时省略
    /**
     * <strong>example:</strong>
     * <p>1700003600000</p>
     */
    @NameInMap("end_at")
    public String endAt;

    public static BadgeWearHistoryItem build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearHistoryItem self = new BadgeWearHistoryItem();
        return TeaModel.build(map, self);
    }

    public BadgeWearHistoryItem setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BadgeWearHistoryItem setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeWearHistoryItem setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeWearHistoryItem setAssignmentVersion(String assignmentVersion) {
        this.assignmentVersion = assignmentVersion;
        return this;
    }
    public String getAssignmentVersion() {
        return this.assignmentVersion;
    }

    public BadgeWearHistoryItem setWearVersion(String wearVersion) {
        this.wearVersion = wearVersion;
        return this;
    }
    public String getWearVersion() {
        return this.wearVersion;
    }

    public BadgeWearHistoryItem setStartAt(String startAt) {
        this.startAt = startAt;
        return this;
    }
    public String getStartAt() {
        return this.startAt;
    }

    public BadgeWearHistoryItem setEndAt(String endAt) {
        this.endAt = endAt;
        return this;
    }
    public String getEndAt() {
        return this.endAt;
    }

}
