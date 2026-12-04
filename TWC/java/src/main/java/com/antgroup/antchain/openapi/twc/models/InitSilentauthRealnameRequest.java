// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class InitSilentauthRealnameRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 机构账号ID
    @NameInMap("organization_id")
    @Validation(required = true)
    public String organizationId;

    // 经办人id
    @NameInMap("user_id")
    @Validation(required = true)
    public String userId;

    public static InitSilentauthRealnameRequest build(java.util.Map<String, ?> map) throws Exception {
        InitSilentauthRealnameRequest self = new InitSilentauthRealnameRequest();
        return TeaModel.build(map, self);
    }

    public InitSilentauthRealnameRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public InitSilentauthRealnameRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public InitSilentauthRealnameRequest setOrganizationId(String organizationId) {
        this.organizationId = organizationId;
        return this;
    }
    public String getOrganizationId() {
        return this.organizationId;
    }

    public InitSilentauthRealnameRequest setUserId(String userId) {
        this.userId = userId;
        return this;
    }
    public String getUserId() {
        return this.userId;
    }

}
