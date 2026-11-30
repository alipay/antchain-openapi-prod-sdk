// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class QuerySilentauthAuthRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 授权流程ID（auth.create 的返回值）
    @NameInMap("auth_id")
    @Validation(required = true)
    public String authId;

    public static QuerySilentauthAuthRequest build(java.util.Map<String, ?> map) throws Exception {
        QuerySilentauthAuthRequest self = new QuerySilentauthAuthRequest();
        return TeaModel.build(map, self);
    }

    public QuerySilentauthAuthRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QuerySilentauthAuthRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QuerySilentauthAuthRequest setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

}
