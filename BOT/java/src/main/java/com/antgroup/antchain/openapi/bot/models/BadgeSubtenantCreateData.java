// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class BadgeSubtenantCreateData extends TeaModel {
    // 操作ID
    /**
     * <strong>example:</strong>
     * <p>operation_001</p>
     */
    @NameInMap("operation_id")
    @Validation(required = true)
    public String operationId;

    // 客户租户ID
    /**
     * <strong>example:</strong>
     * <p>tenant_001</p>
     */
    @NameInMap("tenant_id")
    @Validation(required = true)
    public String tenantId;

    // 父租户ID
    /**
     * <strong>example:</strong>
     * <p>parent_001</p>
     */
    @NameInMap("parent_tenant_id")
    @Validation(required = true)
    public String parentTenantId;

    // 开通状态：READY、PENDING、RETRYABLE_FAILED 或 BLOCKED
    /**
     * <strong>example:</strong>
     * <p>READY</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 是否可重试
    /**
     * <strong>example:</strong>
     * <p>false</p>
     */
    @NameInMap("retryable")
    @Validation(required = true)
    public Boolean retryable;

    // 是否可收设备；须同时满足 status=READY 和本字段为 true
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("can_receive_devices")
    @Validation(required = true)
    public Boolean canReceiveDevices;

    // 待完成步骤
    /**
     * <strong>example:</strong>
     * <p>BADGE_SUBTENANT_ACTIVATE</p>
     */
    @NameInMap("pending_step")
    public String pendingStep;

    // 错误码（示例为占位值）
    /**
     * <strong>example:</strong>
     * <p>ERROR_CODE</p>
     */
    @NameInMap("error_code")
    public String errorCode;

    // 开通各步骤结果；未完成时为空对象。可选 applications 对象包含 iot_center 字符串。
    /**
     * <strong>example:</strong>
     * <p>{}</p>
     */
    @NameInMap("steps")
    @Validation(required = true)
    public BadgeSubtenantCreateSteps steps;

    public static BadgeSubtenantCreateData build(java.util.Map<String, ?> map) throws Exception {
        BadgeSubtenantCreateData self = new BadgeSubtenantCreateData();
        return TeaModel.build(map, self);
    }

    public BadgeSubtenantCreateData setOperationId(String operationId) {
        this.operationId = operationId;
        return this;
    }
    public String getOperationId() {
        return this.operationId;
    }

    public BadgeSubtenantCreateData setTenantId(String tenantId) {
        this.tenantId = tenantId;
        return this;
    }
    public String getTenantId() {
        return this.tenantId;
    }

    public BadgeSubtenantCreateData setParentTenantId(String parentTenantId) {
        this.parentTenantId = parentTenantId;
        return this;
    }
    public String getParentTenantId() {
        return this.parentTenantId;
    }

    public BadgeSubtenantCreateData setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public BadgeSubtenantCreateData setRetryable(Boolean retryable) {
        this.retryable = retryable;
        return this;
    }
    public Boolean getRetryable() {
        return this.retryable;
    }

    public BadgeSubtenantCreateData setCanReceiveDevices(Boolean canReceiveDevices) {
        this.canReceiveDevices = canReceiveDevices;
        return this;
    }
    public Boolean getCanReceiveDevices() {
        return this.canReceiveDevices;
    }

    public BadgeSubtenantCreateData setPendingStep(String pendingStep) {
        this.pendingStep = pendingStep;
        return this;
    }
    public String getPendingStep() {
        return this.pendingStep;
    }

    public BadgeSubtenantCreateData setErrorCode(String errorCode) {
        this.errorCode = errorCode;
        return this;
    }
    public String getErrorCode() {
        return this.errorCode;
    }

    public BadgeSubtenantCreateData setSteps(BadgeSubtenantCreateSteps steps) {
        this.steps = steps;
        return this;
    }
    public BadgeSubtenantCreateSteps getSteps() {
        return this.steps;
    }

}
