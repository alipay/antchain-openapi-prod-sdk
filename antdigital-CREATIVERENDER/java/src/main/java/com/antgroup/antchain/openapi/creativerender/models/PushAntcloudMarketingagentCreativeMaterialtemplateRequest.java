// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class PushAntcloudMarketingagentCreativeMaterialtemplateRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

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

    // Creative 产品编码。可选 RETAIL（零售）或 FUND（基金）。
    @NameInMap("product_code")
    @Validation(required = true)
    public String productCode;

    // 固定传 VIDEO。支持 MP4、MOV、WEBM，文件扩展名须与类型一致，单文件最大 100 MiB。
    @NameInMap("material_type")
    @Validation(required = true)
    public String materialType;

    // 目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需要对应空间的素材管理权限。
    @NameInMap("space_type")
    @Validation(required = true)
    public String spaceType;

    // 视频实际时长，必填。以秒为单位传十进制字符串，取值大于 0 且不超过 30，支持小数。
    @NameInMap("duration_seconds")
    @Validation(required = true)
    public String durationSeconds;

    // 每次上传视频均必填，由调用方生成，最多 64 个字符。同一用户在同一租户重试同一次上传时沿用原值，以复用原任务。新文件或新请求使用新值。
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 模板展示名称。省略时使用上传文件的原文件名。
    @NameInMap("name")
    public String name;

    // 选填一个视频场景。GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
    @NameInMap("scene")
    public String scene;

    public static PushAntcloudMarketingagentCreativeMaterialtemplateRequest build(java.util.Map<String, ?> map) throws Exception {
        PushAntcloudMarketingagentCreativeMaterialtemplateRequest self = new PushAntcloudMarketingagentCreativeMaterialtemplateRequest();
        return TeaModel.build(map, self);
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setProductCode(String productCode) {
        this.productCode = productCode;
        return this;
    }
    public String getProductCode() {
        return this.productCode;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setMaterialType(String materialType) {
        this.materialType = materialType;
        return this;
    }
    public String getMaterialType() {
        return this.materialType;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setSpaceType(String spaceType) {
        this.spaceType = spaceType;
        return this;
    }
    public String getSpaceType() {
        return this.spaceType;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setDurationSeconds(String durationSeconds) {
        this.durationSeconds = durationSeconds;
        return this;
    }
    public String getDurationSeconds() {
        return this.durationSeconds;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public PushAntcloudMarketingagentCreativeMaterialtemplateRequest setScene(String scene) {
        this.scene = scene;
        return this;
    }
    public String getScene() {
        return this.scene;
    }

}
