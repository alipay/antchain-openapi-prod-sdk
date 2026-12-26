// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class CreateBadgeSubtenantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标租户 ID，长度 1–128 字符
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    // 初始管理员外部用户 ID，长度 1–128 字符
    @NameInMap("initial_admin_external_user_id")
    @Validation(required = true)
    public String initialAdminExternalUserId;

    // 应用编码，IOT_CENTER
    @NameInMap("application_codes")
    @Validation(required = true)
    public String applicationCodes;

    // 幂等键，长度 1–128 字符
    @NameInMap("idempotency_key")
    @Validation(required = true)
    public String idempotencyKey;

    // 操作原因，长度 1–512 字符
    @NameInMap("reason")
    @Validation(required = true)
    public String reason;

    public static CreateBadgeSubtenantRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateBadgeSubtenantRequest self = new CreateBadgeSubtenantRequest();
        return TeaModel.build(map, self);
    }

    public CreateBadgeSubtenantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateBadgeSubtenantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateBadgeSubtenantRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

    public CreateBadgeSubtenantRequest setInitialAdminExternalUserId(String initialAdminExternalUserId) {
        this.initialAdminExternalUserId = initialAdminExternalUserId;
        return this;
    }
    public String getInitialAdminExternalUserId() {
        return this.initialAdminExternalUserId;
    }

    public CreateBadgeSubtenantRequest setApplicationCodes(String applicationCodes) {
        this.applicationCodes = applicationCodes;
        return this;
    }
    public String getApplicationCodes() {
        return this.applicationCodes;
    }

    public CreateBadgeSubtenantRequest setIdempotencyKey(String idempotencyKey) {
        this.idempotencyKey = idempotencyKey;
        return this;
    }
    public String getIdempotencyKey() {
        return this.idempotencyKey;
    }

    public CreateBadgeSubtenantRequest setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
