// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearBindData extends TeaModel {
    // 操作号
    /**
     * <strong>example:</strong>
     * <p>op_001</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 操作类型，固定为 BIND
    /**
     * <strong>example:</strong>
     * <p>BIND</p>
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

    // 设备归属版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("assignment_version")
    @Validation(required = true)
    public String assignmentVersion;

    // 佩戴关系版本
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("wear_version")
    @Validation(required = true)
    public String wearVersion;

    // 生效时间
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

    // 操作状态，成功为 SUCCEEDED
    /**
     * <strong>example:</strong>
     * <p>SUCCEEDED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    public static BadgeWearBindData build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearBindData self = new BadgeWearBindData();
        return TeaModel.build(map, self);
    }

    public BadgeWearBindData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeWearBindData setAction(String action) {
        this.action = action;
        return this;
    }
    public String getAction() {
        return this.action;
    }

    public BadgeWearBindData setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeWearBindData setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeWearBindData setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public BadgeWearBindData setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BadgeWearBindData setAssignmentVersion(String assignmentVersion) {
        this.assignmentVersion = assignmentVersion;
        return this;
    }
    public String getAssignmentVersion() {
        return this.assignmentVersion;
    }

    public BadgeWearBindData setWearVersion(String wearVersion) {
        this.wearVersion = wearVersion;
        return this;
    }
    public String getWearVersion() {
        return this.wearVersion;
    }

    public BadgeWearBindData setEffectiveAt(String effectiveAt) {
        this.effectiveAt = effectiveAt;
        return this;
    }
    public String getEffectiveAt() {
        return this.effectiveAt;
    }

    public BadgeWearBindData setAffectedCount(String affectedCount) {
        this.affectedCount = affectedCount;
        return this;
    }
    public String getAffectedCount() {
        return this.affectedCount;
    }

    public BadgeWearBindData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
