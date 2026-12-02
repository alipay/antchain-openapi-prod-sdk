// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing.models;

import com.aliyun.tea.*;

public class QueryZolozhkRaasIdproofingWebhookRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static QueryZolozhkRaasIdproofingWebhookRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryZolozhkRaasIdproofingWebhookRequest self = new QueryZolozhkRaasIdproofingWebhookRequest();
        return TeaModel.build(map, self);
    }

    public QueryZolozhkRaasIdproofingWebhookRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryZolozhkRaasIdproofingWebhookRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
