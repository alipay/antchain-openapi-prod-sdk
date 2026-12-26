// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class StatusBadgeSubtenantmemberRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标直属客户租户ID，长度1–128；须为当前就绪的直属客户
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 成员外部用户ID，长度1–128
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 幂等键，长度1–128；同主体、动作、键及业务参数重放原结果，参数改变冲突
    @NameInMap("idempotency_key")
    @Validation(required = true)
    public String idempotencyKey;

    // 期望版本，正int64字符串；取成员查询的工牌授权version，冲突后重读
    @NameInMap("expected_version")
    @Validation(required = true)
    public String expectedVersion;

    // 目标工牌授权状态：ACTIVE或SUSPENDED；启用复核IAM，停用仅影响本应用工牌角色
    @NameInMap("status")
    @Validation(required = true)
    public String status;

    // 操作原因，长度1–512
    @NameInMap("reason")
    @Validation(required = true)
    public String reason;

    public static StatusBadgeSubtenantmemberRequest build(java.util.Map<String, ?> map) throws Exception {
        StatusBadgeSubtenantmemberRequest self = new StatusBadgeSubtenantmemberRequest();
        return TeaModel.build(map, self);
    }

    public StatusBadgeSubtenantmemberRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public StatusBadgeSubtenantmemberRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public StatusBadgeSubtenantmemberRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public StatusBadgeSubtenantmemberRequest setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public StatusBadgeSubtenantmemberRequest setIdempotencyKey(String idempotencyKey) {
        this.idempotencyKey = idempotencyKey;
        return this;
    }
    public String getIdempotencyKey() {
        return this.idempotencyKey;
    }

    public StatusBadgeSubtenantmemberRequest setExpectedVersion(String expectedVersion) {
        this.expectedVersion = expectedVersion;
        return this;
    }
    public String getExpectedVersion() {
        return this.expectedVersion;
    }

    public StatusBadgeSubtenantmemberRequest setStatus(String status) {
        this.status = status;
        return this;
    }
    public String getStatus() {
        return this.status;
    }

    public StatusBadgeSubtenantmemberRequest setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
