// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class ExpireBadgeWearRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标租户 ID，长度 1–128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作人 ID，长度 1–128
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 操作号，长度 1–128；同号同参重放原回执，跨动作或参数冲突
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 员工 ID，长度 1–128
    @NameInMap("employee_id")
    @Validation(required = true)
    public String employeeId;

    // 离职截止时间，正 int64 Unix 毫秒，不晚于服务端当前时刻
    @NameInMap("effective_at")
    @Validation(required = true)
    public String effectiveAt;

    public static ExpireBadgeWearRequest build(java.util.Map<String, ?> map) throws Exception {
        ExpireBadgeWearRequest self = new ExpireBadgeWearRequest();
        return TeaModel.build(map, self);
    }

    public ExpireBadgeWearRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ExpireBadgeWearRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ExpireBadgeWearRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public ExpireBadgeWearRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public ExpireBadgeWearRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public ExpireBadgeWearRequest setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public ExpireBadgeWearRequest setEffectiveAt(String effectiveAt) {
        this.effectiveAt = effectiveAt;
        return this;
    }
    public String getEffectiveAt() {
        return this.effectiveAt;
    }

}
