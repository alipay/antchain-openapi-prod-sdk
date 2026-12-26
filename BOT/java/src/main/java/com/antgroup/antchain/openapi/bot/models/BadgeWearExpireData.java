// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeWearExpireData extends TeaModel {
    // 操作号
    /**
     * <strong>example:</strong>
     * <p>op_expire_001</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 动作，固定 EXPIRE
    /**
     * <strong>example:</strong>
     * <p>EXPIRE</p>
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

    // 离职截止时间，Unix 毫秒
    /**
     * <strong>example:</strong>
     * <p>1700000000000</p>
     */
    @NameInMap("effective_at")
    @Validation(required = true)
    public String effectiveAt;

    // 受影响的关系数量
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("affected_count")
    @Validation(required = true)
    public String affectedCount;

    // 状态，固定 SUCCEEDED
    /**
     * <strong>example:</strong>
     * <p>SUCCEEDED</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    public static BadgeWearExpireData build(java.util.Map<String, ?> map) throws Exception {
        BadgeWearExpireData self = new BadgeWearExpireData();
        return TeaModel.build(map, self);
    }

    public BadgeWearExpireData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeWearExpireData setAction(String action) {
        this.action = action;
        return this;
    }
    public String getAction() {
        return this.action;
    }

    public BadgeWearExpireData setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BadgeWearExpireData setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BadgeWearExpireData setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public BadgeWearExpireData setEffectiveAt(String effectiveAt) {
        this.effectiveAt = effectiveAt;
        return this;
    }
    public String getEffectiveAt() {
        return this.effectiveAt;
    }

    public BadgeWearExpireData setAffectedCount(String affectedCount) {
        this.affectedCount = affectedCount;
        return this;
    }
    public String getAffectedCount() {
        return this.affectedCount;
    }

    public BadgeWearExpireData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

}
