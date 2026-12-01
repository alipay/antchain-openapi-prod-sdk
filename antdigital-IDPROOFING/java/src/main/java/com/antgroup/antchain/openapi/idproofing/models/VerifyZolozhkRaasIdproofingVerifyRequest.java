// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing.models;

import com.aliyun.tea.*;

public class VerifyZolozhkRaasIdproofingVerifyRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static VerifyZolozhkRaasIdproofingVerifyRequest build(java.util.Map<String, ?> map) throws Exception {
        VerifyZolozhkRaasIdproofingVerifyRequest self = new VerifyZolozhkRaasIdproofingVerifyRequest();
        return TeaModel.build(map, self);
    }

    public VerifyZolozhkRaasIdproofingVerifyRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public VerifyZolozhkRaasIdproofingVerifyRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
