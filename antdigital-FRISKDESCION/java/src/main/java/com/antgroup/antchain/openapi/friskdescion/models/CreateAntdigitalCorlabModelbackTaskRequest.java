// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.friskdescion.models;

import com.aliyun.tea.*;

public class CreateAntdigitalCorlabModelbackTaskRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 文件唯一ID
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

    // 创建任务时回溯的产品
    @NameInMap("product_codes")
    @Validation(required = true)
    public java.util.List<String> productCodes;

    // 样本记录名，不传为file_id
    @NameInMap("sample_file_name")
    @Validation(required = true)
    public String sampleFileName;

    // 目前只支持MD5,SHA_256两种加密方式
    @NameInMap("key_type")
    @Validation(required = true)
    public String keyType;

    // 客户方唯一code
    @NameInMap("unique_code")
    @Validation(required = true)
    public String uniqueCode;

    // 添加二级租户字段，方便客户识别二级租户信息
    @NameInMap("sub_tenant_name")
    public String subTenantName;

    public static CreateAntdigitalCorlabModelbackTaskRequest build(java.util.Map<String, ?> map) throws Exception {
        CreateAntdigitalCorlabModelbackTaskRequest self = new CreateAntdigitalCorlabModelbackTaskRequest();
        return TeaModel.build(map, self);
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setProductCodes(java.util.List<String> productCodes) {
        this.productCodes = productCodes;
        return this;
    }
    public java.util.List<String> getProductCodes() {
        return this.productCodes;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setSampleFileName(String sampleFileName) {
        this.sampleFileName = sampleFileName;
        return this;
    }
    public String getSampleFileName() {
        return this.sampleFileName;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setKeyType(String keyType) {
        this.keyType = keyType;
        return this;
    }
    public String getKeyType() {
        return this.keyType;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setUniqueCode(String uniqueCode) {
        this.uniqueCode = uniqueCode;
        return this;
    }
    public String getUniqueCode() {
        return this.uniqueCode;
    }

    public CreateAntdigitalCorlabModelbackTaskRequest setSubTenantName(String subTenantName) {
        this.subTenantName = subTenantName;
        return this;
    }
    public String getSubTenantName() {
        return this.subTenantName;
    }

}
