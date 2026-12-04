// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creative.models;

import com.aliyun.tea.*;

public class DeleteVideogenerationRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 供应商任务id
    @NameInMap("provider_task_id")
    @Validation(required = true)
    public String providerTaskId;

    public static DeleteVideogenerationRequest build(java.util.Map<String, ?> map) throws Exception {
        DeleteVideogenerationRequest self = new DeleteVideogenerationRequest();
        return TeaModel.build(map, self);
    }

    public DeleteVideogenerationRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DeleteVideogenerationRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DeleteVideogenerationRequest setProviderTaskId(String providerTaskId) {
        this.providerTaskId = providerTaskId;
        return this;
    }
    public String getProviderTaskId() {
        return this.providerTaskId;
    }

}
