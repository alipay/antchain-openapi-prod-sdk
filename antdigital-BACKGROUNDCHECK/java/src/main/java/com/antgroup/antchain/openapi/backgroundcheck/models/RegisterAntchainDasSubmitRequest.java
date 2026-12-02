// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.backgroundcheck.models;

import com.aliyun.tea.*;

public class RegisterAntchainDasSubmitRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // string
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

    // 被调类型
    @NameInMap("package_type")
    @Validation(required = true)
    public String packageType;

    // 姓名，2~15 个汉字
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 身份证
    @NameInMap("cert_no")
    @Validation(required = true)
    public String certNo;

    // 手机号
    @NameInMap("phone")
    @Validation(required = true)
    public String phone;

    // 学习经历
    @NameInMap("educations")
    @Validation(required = true)
    public java.util.List<Education> educations;

    public static RegisterAntchainDasSubmitRequest build(java.util.Map<String, ?> map) throws Exception {
        RegisterAntchainDasSubmitRequest self = new RegisterAntchainDasSubmitRequest();
        return TeaModel.build(map, self);
    }

    public RegisterAntchainDasSubmitRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public RegisterAntchainDasSubmitRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public RegisterAntchainDasSubmitRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public RegisterAntchainDasSubmitRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public RegisterAntchainDasSubmitRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public RegisterAntchainDasSubmitRequest setPackageType(String packageType) {
        this.packageType = packageType;
        return this;
    }
    public String getPackageType() {
        return this.packageType;
    }

    public RegisterAntchainDasSubmitRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public RegisterAntchainDasSubmitRequest setCertNo(String certNo) {
        this.certNo = certNo;
        return this;
    }
    public String getCertNo() {
        return this.certNo;
    }

    public RegisterAntchainDasSubmitRequest setPhone(String phone) {
        this.phone = phone;
        return this;
    }
    public String getPhone() {
        return this.phone;
    }

    public RegisterAntchainDasSubmitRequest setEducations(java.util.List<Education> educations) {
        this.educations = educations;
        return this;
    }
    public java.util.List<Education> getEducations() {
        return this.educations;
    }

}
