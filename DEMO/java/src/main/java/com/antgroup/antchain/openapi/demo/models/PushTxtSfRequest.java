// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.demo.models;

import com.aliyun.tea.*;

public class PushTxtSfRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 22
    @NameInMap("use")
    @Validation(required = true)
    public PreTestUse use;

    // 3
    @NameInMap("name")
    public String name;

    public static PushTxtSfRequest build(java.util.Map<String, ?> map) throws Exception {
        PushTxtSfRequest self = new PushTxtSfRequest();
        return TeaModel.build(map, self);
    }

    public PushTxtSfRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushTxtSfRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public PushTxtSfRequest setUse(PreTestUse use) {
        this.use = use;
        return this;
    }
    public PreTestUse getUse() {
        return this.use;
    }

    public PushTxtSfRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

}
