// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class UnbindBadgeWearRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标客户租户 ID，长度 1–128。
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 操作人 ID，长度 1–128；SELF 模式须等于 employee_id。
    @NameInMap("operator_id")
    @Validation(required = true)
    public String operatorId;

    // 操作模式：ADMIN 或 SELF。SELF 须本人操作；ADMIN 代办由 Core 授权。
    @NameInMap("mode")
    @Validation(required = true)
    public String mode;

    // 员工 ID，长度 1–128；SELF 模式须等于 operator_id。
    @NameInMap("employee_id")
    @Validation(required = true)
    public String employeeId;

    // 可信设备 ID，长度 1–128；实际持有人和企业须一致。
    @NameInMap("trust_device_id")
    @Validation(required = true)
    public String trustDeviceId;

    // 操作号，长度 1–128；同号同参重放原回执，跨动作或参数冲突。
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 预期分配版本，正 int64 字符串；须与最新设备查询版本一致。
    @NameInMap("expected_assignment_version")
    @Validation(required = true)
    public String expectedAssignmentVersion;

    // 预期佩戴版本，非负 int64 字符串；须与最新设备查询版本一致。
    @NameInMap("expected_wear_version")
    @Validation(required = true)
    public String expectedWearVersion;

    public static UnbindBadgeWearRequest build(java.util.Map<String, ?> map) throws Exception {
        UnbindBadgeWearRequest self = new UnbindBadgeWearRequest();
        return TeaModel.build(map, self);
    }

    public UnbindBadgeWearRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public UnbindBadgeWearRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public UnbindBadgeWearRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public UnbindBadgeWearRequest setOperatorId(String operatorId) {
        this.operatorId = operatorId;
        return this;
    }
    public String getOperatorId() {
        return this.operatorId;
    }

    public UnbindBadgeWearRequest setMode(String mode) {
        this.mode = mode;
        return this;
    }
    public String getMode() {
        return this.mode;
    }

    public UnbindBadgeWearRequest setEmployeeId(String employeeId) {
        this.employeeId = employeeId;
        return this;
    }
    public String getEmployeeId() {
        return this.employeeId;
    }

    public UnbindBadgeWearRequest setTrustDeviceId(String trustDeviceId) {
        this.trustDeviceId = trustDeviceId;
        return this;
    }
    public String getTrustDeviceId() {
        return this.trustDeviceId;
    }

    public UnbindBadgeWearRequest setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public UnbindBadgeWearRequest setExpectedAssignmentVersion(String expectedAssignmentVersion) {
        this.expectedAssignmentVersion = expectedAssignmentVersion;
        return this;
    }
    public String getExpectedAssignmentVersion() {
        return this.expectedAssignmentVersion;
    }

    public UnbindBadgeWearRequest setExpectedWearVersion(String expectedWearVersion) {
        this.expectedWearVersion = expectedWearVersion;
        return this;
    }
    public String getExpectedWearVersion() {
        return this.expectedWearVersion;
    }

}
