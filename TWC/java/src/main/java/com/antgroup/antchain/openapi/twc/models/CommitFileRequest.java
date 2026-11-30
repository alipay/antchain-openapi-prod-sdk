// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.twc.models;

import com.aliyun.tea.*;

public class CommitFileRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 授权流程ID
    @NameInMap("auth_id")
    @Validation(required = true)
    public String authId;

    // 授权书文件ID
    @NameInMap("file_id")
    @Validation(required = true)
    public String fileId;

    // 电子认证服务协议文件ID，拆分模式必填
    @NameInMap("ca_agreement_file_id")
    public String caAgreementFileId;

    // 来源租户ID，归属校验
    @NameInMap("src_tenant_id")
    public String srcTenantId;

    // 来源商户，归属校验
    @NameInMap("src_merchant_id")
    public String srcMerchantId;

    public static CommitFileRequest build(java.util.Map<String, ?> map) throws Exception {
        CommitFileRequest self = new CommitFileRequest();
        return TeaModel.build(map, self);
    }

    public CommitFileRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CommitFileRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CommitFileRequest setAuthId(String authId) {
        this.authId = authId;
        return this;
    }
    public String getAuthId() {
        return this.authId;
    }

    public CommitFileRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public CommitFileRequest setCaAgreementFileId(String caAgreementFileId) {
        this.caAgreementFileId = caAgreementFileId;
        return this;
    }
    public String getCaAgreementFileId() {
        return this.caAgreementFileId;
    }

    public CommitFileRequest setSrcTenantId(String srcTenantId) {
        this.srcTenantId = srcTenantId;
        return this;
    }
    public String getSrcTenantId() {
        return this.srcTenantId;
    }

    public CommitFileRequest setSrcMerchantId(String srcMerchantId) {
        this.srcMerchantId = srcMerchantId;
        return this;
    }
    public String getSrcMerchantId() {
        return this.srcMerchantId;
    }

}
