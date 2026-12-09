// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CommitSilentauthFileRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 授权流程ID
    @NameInMap("auth_id")
    @Validation(required = true)
    public String authId;

    // 授权文件id
    @NameInMap("auth_file_id")
    @Validation(required = true)
    public String authFileId;

    public static CommitSilentauthFileRequest build(java.util.Map<String, ?> map) throws Exception {
        CommitSilentauthFileRequest self = new CommitSilentauthFileRequest();
        return TeaModel.build(map, self);
    }

    public CommitSilentauthFileRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CommitSilentauthFileRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CommitSilentauthFileRequest setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

    public CommitSilentauthFileRequest setAuthFileId(String authFileId) {
        this.authFileId = authFileId;
        return this;
    }
    public String getAuthFileId() {
        return this.authFileId;
    }

}
