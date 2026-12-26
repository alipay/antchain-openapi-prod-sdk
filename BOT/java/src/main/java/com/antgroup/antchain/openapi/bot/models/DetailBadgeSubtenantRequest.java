// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot.models;

import com.aliyun.tea.*;

public class DetailBadgeSubtenantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 目标直属客户租户 ID，长度 1–128；须存在直属关系
    @NameInMap("target_tenant_id")
    @Validation(required = true)
    public String targetTenantId;

    public static DetailBadgeSubtenantRequest build(java.util.Map<String, ?> map) throws Exception {
        DetailBadgeSubtenantRequest self = new DetailBadgeSubtenantRequest();
        return TeaModel.build(map, self);
    }

    public DetailBadgeSubtenantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DetailBadgeSubtenantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DetailBadgeSubtenantRequest setTargetTenantId(String targetTenantId) {
        this.targetTenantId = targetTenantId;
        return this;
    }
    public String getTargetTenantId() {
        return this.targetTenantId;
    }

}
