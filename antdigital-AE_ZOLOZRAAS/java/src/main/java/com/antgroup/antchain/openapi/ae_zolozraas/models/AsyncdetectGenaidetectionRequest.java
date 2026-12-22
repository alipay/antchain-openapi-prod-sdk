// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ae_zolozraas.models;

import com.aliyun.tea.*;

public class AsyncdetectGenaidetectionRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    public static AsyncdetectGenaidetectionRequest build(java.util.Map<String, ?> map) throws Exception {
        AsyncdetectGenaidetectionRequest self = new AsyncdetectGenaidetectionRequest();
        return TeaModel.build(map, self);
    }

    public AsyncdetectGenaidetectionRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public AsyncdetectGenaidetectionRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

}
