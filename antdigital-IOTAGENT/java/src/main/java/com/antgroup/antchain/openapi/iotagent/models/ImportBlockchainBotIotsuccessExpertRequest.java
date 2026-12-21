// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ImportBlockchainBotIotsuccessExpertRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 已确认暂存文件的fileId：先经现有 files/uploadurl 上传 ZIP、files/confirm 确认后取得
    /**
     * <p>待上传文件</p>
     */
    @NameInMap("fileObject")
    public java.io.InputStream fileObject;

    /**
     * <p>待上传文件名</p>
     */
    @NameInMap("fileObjectName")
    public String fileObjectName;

    @NameInMap("file_id")
    @Validation(required = true)
    public String fileId;

    // 导入请求号，认证租户与目标操作内唯一；同号同摘要回原结果，同号不同摘要拒绝
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 更新已有专家时携带的专家插件ID
    @NameInMap("expert_id")
    public String expertId;

    // 更新已有专家时携带的乐观修订号
    @NameInMap("expected_revision")
    public String expectedRevision;

    public static ImportBlockchainBotIotsuccessExpertRequest build(java.util.Map<String, ?> map) throws Exception {
        ImportBlockchainBotIotsuccessExpertRequest self = new ImportBlockchainBotIotsuccessExpertRequest();
        return TeaModel.build(map, self);
    }

    public ImportBlockchainBotIotsuccessExpertRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public ImportBlockchainBotIotsuccessExpertRequest setExpectedRevision(String expectedRevision) {
        this.expectedRevision = expectedRevision;
        return this;
    }
    public String getExpectedRevision() {
        return this.expectedRevision;
    }

}
