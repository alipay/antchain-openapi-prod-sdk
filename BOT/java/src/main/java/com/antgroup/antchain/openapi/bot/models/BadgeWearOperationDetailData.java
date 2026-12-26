// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearOperationDetailData extends TeaModel {
    // 操作号
    /**
     * <strong>example:</strong>
     * <p>operation_001</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 操作类型：BIND、UNBIND 或 EXPIRE
    /**
     * <strong>example:</strong>
     * <p>BIND</p>
     */
    @NameInMap("action")
    @Validation(required = true)
    public String action;

    // 目标客户租户 ID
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

    // 操作者 ID
    /**
     * <strong>example:</strong>
     * <p>operator_001</p>
     */
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 生效时间，Unix 毫秒
    /**
     * <strong>example:</strong>
     * <p>1700000000000</p>
     */
    @NameInMap("effective_at")
    @Validation(required = true)
    public String effectiveAt;

    // 受影响数量
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("affected_count")
    @Validation(required = true)
    public String affectedCount;

    // 回执状态：SUCCEEDED
    /**
     * <strong>example:</strong>
     * <p>SUCCEEDED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 可信设备 ID；单台领退返回
    /**
     * <strong>example:</strong>
     * <p>device_001</p>
     */
    @NameInMap("trust_device_id")
    public String trustDeviceId;

    // 分配版本；单台领退返回
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("assignment_version")
    public String assignmentVersion;

    // 佩戴版本；单台领退返回
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("wear_version")
    public String wearVersion;

    public static BadgeWearOperationDetailData build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearOperationDetailData self = new BadgeWearOperationDetailData();
        return TeaModel.build(map, self);
    }

    public BadgeWearOperationDetailData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeWearOperationDetailData setAction(String action) {
        this.action = action;
        return this;
    }
    public String getAction() {
        return this.action;
    }

    public BadgeWearOperationDetailData setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeWearOperationDetailData setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeWearOperationDetailData setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public BadgeWearOperationDetailData setEffectiveAt(String effectiveAt) {
        this.effectiveAt = effectiveAt;
        return this;
    }
    public String getEffectiveAt() {
        return this.effectiveAt;
    }

    public BadgeWearOperationDetailData setAffectedCount(String affectedCount) {
        this.affectedCount = affectedCount;
        return this;
    }
    public String getAffectedCount() {
        return this.affectedCount;
    }

    public BadgeWearOperationDetailData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public BadgeWearOperationDetailData setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BadgeWearOperationDetailData setAssignmentVersion(String assignmentVersion) {
        this.assignmentVersion = assignmentVersion;
        return this;
    }
    public String getAssignmentVersion() {
        return this.assignmentVersion;
    }

    public BadgeWearOperationDetailData setWearVersion(String wearVersion) {
        this.wearVersion = wearVersion;
        return this;
    }
    public String getWearVersion() {
        return this.wearVersion;
    }

}
