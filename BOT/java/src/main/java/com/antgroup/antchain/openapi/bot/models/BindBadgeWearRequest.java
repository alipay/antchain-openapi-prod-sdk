// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BindBadgeWearRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标客户租户 ID，长度 1–128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作人 ID，长度 1–128；SELF 时须等于 employee_id
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 操作模式：ADMIN 或 SELF；SELF 须 operator_id 等于 employee_id，ADMIN 代办由 Core 授权。
    @NameInMap("mode")
    @Validation(required = true)
    public String mode;

    // 员工 ID，长度 1–128；SELF 时须等于 operator_id。
    @NameInMap("employee_id")
    @Validation(required = true)
    public String employeeId;

    // 可信设备 ID，长度 1–128；一牌同时仅一人。
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 操作号，长度 1–128；同根、应用及程序主体下唯一。同号同参重放原回执，跨动作或参数冲突；超时先查询操作回执。
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 期望分配版本，正 int64；取自最新设备查询。
    @NameInMap("expected_assignment_version")
    @Validation(required = true)
    public String expectedAssignmentVersion;

    // 期望佩戴版本，非负 int64；取自最新设备查询。
    @NameInMap("expected_wear_version")
    @Validation(required = true)
    public String expectedWearVersion;

    // Core 确认授权时间，正 int64 Unix 毫秒；重试不更新，不得晚于服务端当前时刻，早于或等于离职截止时拒绝。
    @NameInMap("authorized_at")
    @Validation(required = true)
    public String authorizedAt;

    public static BindBadgeWearRequest build(java.util.Map<String, ?> map) throws Exception {
        BindBadgeWearRequest self = new BindBadgeWearRequest();
        return TeaModel.build(map, self);
    }

    public BindBadgeWearRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public BindBadgeWearRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public BindBadgeWearRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public BindBadgeWearRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public BindBadgeWearRequest setMode(String mode) {
        this.mode = mode;
        return this;
    }
    public String getMode() {
        return this.mode;
    }

    public BindBadgeWearRequest setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public BindBadgeWearRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public BindBadgeWearRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BindBadgeWearRequest setExpectedAssignmentVersion(String expectedAssignmentVersion) {
        this.expectedAssignmentVersion = expectedAssignmentVersion;
        return this;
    }
    public String getExpectedAssignmentVersion() {
        return this.expectedAssignmentVersion;
    }

    public BindBadgeWearRequest setExpectedWearVersion(String expectedWearVersion) {
        this.expectedWearVersion = expectedWearVersion;
        return this;
    }
    public String getExpectedWearVersion() {
        return this.expectedWearVersion;
    }

    public BindBadgeWearRequest setAuthorizedAt(String authorizedAt) {
        this.authorizedAt = authorizedAt;
        return this;
    }
    public String getAuthorizedAt() {
        return this.authorizedAt;
    }

}
