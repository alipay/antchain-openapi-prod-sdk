// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class OnboardBadgeSubtenantmemberRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标直属客户租户 ID，长度 1–128，须当前就绪
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // IAM 外部用户 ID，长度 1–128；按 IAM 归属校验
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 幂等键，长度 1–128；同主体、动作、键及业务参数重放，参数改变冲突
    @NameInMap("idempotency_key")
    @Validation(required = true)
    public String idempotencyKey;

    // 录入或复用成员的原因，长度 1–512
    @NameInMap("reason")
    @Validation(required = true)
    public String reason;

    public static OnboardBadgeSubtenantmemberRequest build(java.util.Map<String, ?> map) throws Exception {
        OnboardBadgeSubtenantmemberRequest self = new OnboardBadgeSubtenantmemberRequest();
        return TeaModel.build(map, self);
    }

    public OnboardBadgeSubtenantmemberRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public OnboardBadgeSubtenantmemberRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public OnboardBadgeSubtenantmemberRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public OnboardBadgeSubtenantmemberRequest setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public OnboardBadgeSubtenantmemberRequest setIdempotencyKey(String idempotencyKey) {
        this.idempotencyKey = idempotencyKey;
        return this;
    }
    public String getIdempotencyKey() {
        return this.idempotencyKey;
    }

    public OnboardBadgeSubtenantmemberRequest setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
