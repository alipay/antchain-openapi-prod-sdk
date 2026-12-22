// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class SaveAntcloudMarketingagentCreativeChunkRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 分片上传会话ID
    @NameInMap("upload_id")
    @Validation(required = true)
    public String uploadId;

    public static SaveAntcloudMarketingagentCreativeChunkRequest build(java.util.Map<String, ?> map) throws Exception {
        SaveAntcloudMarketingagentCreativeChunkRequest self = new SaveAntcloudMarketingagentCreativeChunkRequest();
        return TeaModel.build(map, self);
    }

    public SaveAntcloudMarketingagentCreativeChunkRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SaveAntcloudMarketingagentCreativeChunkRequest setUploadId(String uploadId) {
        this.uploadId = uploadId;
        return this;
    }
    public String getUploadId() {
        return this.uploadId;
    }

}
