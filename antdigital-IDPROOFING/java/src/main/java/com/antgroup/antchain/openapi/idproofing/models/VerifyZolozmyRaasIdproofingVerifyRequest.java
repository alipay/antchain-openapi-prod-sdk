// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing.models;

import com.aliyun.tea.*;

public class VerifyZolozmyRaasIdproofingVerifyRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static VerifyZolozmyRaasIdproofingVerifyRequest build(java.util.Map<String, ?> map) throws Exception {
        VerifyZolozmyRaasIdproofingVerifyRequest self = new VerifyZolozmyRaasIdproofingVerifyRequest();
        return TeaModel.build(map, self);
    }

    public VerifyZolozmyRaasIdproofingVerifyRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public VerifyZolozmyRaasIdproofingVerifyRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
