// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.demowork.models;

import com.aliyun.tea.*;

public class QueryRoleRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static QueryRoleRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryRoleRequest self = new QueryRoleRequest();
        return TeaModel.build(map, self);
    }

    public QueryRoleRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryRoleRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
