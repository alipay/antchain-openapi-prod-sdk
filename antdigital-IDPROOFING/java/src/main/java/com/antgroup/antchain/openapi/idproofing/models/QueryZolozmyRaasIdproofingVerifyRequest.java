// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing.models;

import com.aliyun.tea.*;

public class QueryZolozmyRaasIdproofingVerifyRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static QueryZolozmyRaasIdproofingVerifyRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryZolozmyRaasIdproofingVerifyRequest self = new QueryZolozmyRaasIdproofingVerifyRequest();
        return TeaModel.build(map, self);
    }

    public QueryZolozmyRaasIdproofingVerifyRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryZolozmyRaasIdproofingVerifyRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
