// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.mx_zolozraas.models;

import com.aliyun.tea.*;

public class CheckRealidVoneRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static CheckRealidVoneRequest build(java.util.Map<String, ?> map) throws Exception {
        CheckRealidVoneRequest self = new CheckRealidVoneRequest();
        return TeaModel.build(map, self);
    }

    public CheckRealidVoneRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CheckRealidVoneRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
