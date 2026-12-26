// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class SyncBadgeSubtenantmemberRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标直属客户租户 ID，长度 1–128
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 外部用户ID，长度 1–128
    @NameInMap("external_user_id")
    @Validation(required = true)
    public String externalUserId;

    // 幂等键，长度 1–128；同主体、动作、键及参数重放原结果，参数改变冲突
    @NameInMap("idempotency_key")
    @Validation(required = true)
    public String idempotencyKey;

    // 期望版本，正 int64；取成员查询的工牌授权 version，冲突后重读
    @NameInMap("expected_version")
    @Validation(required = true)
    public String expectedVersion;

    // 操作原因，长度 1–512
    @NameInMap("reason")
    @Validation(required = true)
    public String reason;

    public static SyncBadgeSubtenantmemberRequest build(java.util.Map<String, ?> map) throws Exception {
        SyncBadgeSubtenantmemberRequest self = new SyncBadgeSubtenantmemberRequest();
        return TeaModel.build(map, self);
    }

    public SyncBadgeSubtenantmemberRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SyncBadgeSubtenantmemberRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SyncBadgeSubtenantmemberRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public SyncBadgeSubtenantmemberRequest setExternalUserId(String externalUserId) {
        this.externalUserId = externalUserId;
        return this;
    }
    public String getExternalUserId() {
        return this.externalUserId;
    }

    public SyncBadgeSubtenantmemberRequest setIdempotencyKey(String idempotencyKey) {
        this.idempotencyKey = idempotencyKey;
        return this;
    }
    public String getIdempotencyKey() {
        return this.idempotencyKey;
    }

    public SyncBadgeSubtenantmemberRequest setExpectedVersion(String expectedVersion) {
        this.expectedVersion = expectedVersion;
        return this;
    }
    public String getExpectedVersion() {
        return this.expectedVersion;
    }

    public SyncBadgeSubtenantmemberRequest setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
