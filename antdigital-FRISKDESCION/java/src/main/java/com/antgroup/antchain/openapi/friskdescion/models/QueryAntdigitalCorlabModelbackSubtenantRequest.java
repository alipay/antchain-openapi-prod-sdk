// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.friskdescion.models;

import com.aliyun.tea.*;

public class QueryAntdigitalCorlabModelbackSubtenantRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static QueryAntdigitalCorlabModelbackSubtenantRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryAntdigitalCorlabModelbackSubtenantRequest self = new QueryAntdigitalCorlabModelbackSubtenantRequest();
        return TeaModel.build(map, self);
    }

    public QueryAntdigitalCorlabModelbackSubtenantRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryAntdigitalCorlabModelbackSubtenantRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
