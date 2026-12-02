// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing.models;

import com.aliyun.tea.*;

public class QueryZolozidRaasIdproofingWebhookRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static QueryZolozidRaasIdproofingWebhookRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryZolozidRaasIdproofingWebhookRequest self = new QueryZolozidRaasIdproofingWebhookRequest();
        return TeaModel.build(map, self);
    }

    public QueryZolozidRaasIdproofingWebhookRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryZolozidRaasIdproofingWebhookRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
