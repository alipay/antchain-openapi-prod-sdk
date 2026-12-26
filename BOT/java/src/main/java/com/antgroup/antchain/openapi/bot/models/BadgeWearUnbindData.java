// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearUnbindData extends TeaModel {
    // 操作号
    /**
     * <strong>example:</strong>
     * <p>op_001</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 动作：UNBIND
    /**
     * <strong>example:</strong>
     * <p>UNBIND</p>
     */
    @NameInMap("action")
    @Validation(required = true)
    public String action;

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

    // 操作人 ID
    /**
     * <strong>example:</strong>
     * <p>operator_001</p>
     */
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 可信设备 ID
    /**
     * <strong>example:</strong>
     * <p>device_001</p>
     */
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 设备分配版本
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
     * <p>2</p>
     */
    @NameInMap("wear_version")
    @Validation(required = true)
    public String wearVersion;

    // 生效时间
    /**
     * <strong>example:</strong>
     * <p>1735689600000</p>
     */
    @NameInMap("effective_at")
    @Validation(required = true)
    public String effectiveAt;

    // 影响数量
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("affected_count")
    @Validation(required = true)
    public String affectedCount;

    // 状态：SUCCEEDED
    /**
     * <strong>example:</strong>
     * <p>SUCCEEDED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    public static BadgeWearUnbindData build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearUnbindData self = new BadgeWearUnbindData();
        return TeaModel.build(map, self);
    }

    public BadgeWearUnbindData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeWearUnbindData setAction(String action) {
        this.action = action;
        return this;
    }
    public String getAction() {
        return this.action;
    }

    public BadgeWearUnbindData setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeWearUnbindData setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeWearUnbindData setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public BadgeWearUnbindData setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BadgeWearUnbindData setAssignmentVersion(String assignmentVersion) {
        this.assignmentVersion = assignmentVersion;
        return this;
    }
    public String getAssignmentVersion() {
        return this.assignmentVersion;
    }

    public BadgeWearUnbindData setWearVersion(String wearVersion) {
        this.wearVersion = wearVersion;
        return this;
    }
    public String getWearVersion() {
        return this.wearVersion;
    }

    public BadgeWearUnbindData setEffectiveAt(String effectiveAt) {
        this.effectiveAt = effectiveAt;
        return this;
    }
    public String getEffectiveAt() {
        return this.effectiveAt;
    }

    public BadgeWearUnbindData setAffectedCount(String affectedCount) {
        this.affectedCount = affectedCount;
        return this;
    }
    public String getAffectedCount() {
        return this.affectedCount;
    }

    public BadgeWearUnbindData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
