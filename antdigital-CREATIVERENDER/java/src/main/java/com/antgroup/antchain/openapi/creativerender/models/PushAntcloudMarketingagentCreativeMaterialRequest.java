// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class PushAntcloudMarketingagentCreativeMaterialRequest extends TeaModel {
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

    // 产品类型
    @NameInMap("product_code")
    @Validation(required = true)
    public String productCode;

    // 素材用途，必填，二选一。INPUT_ELEMENT（输入元素）用于登记创作时直接使用的素材，例如商品原图。REFERENCE_STYLE（参考样式）用于登记供创作时参考风格或构图的素材，例如参考海报。
    @NameInMap("material_usage")
    @Validation(required = true)
    public String materialUsage;

    // 固定传 SINGLE，每次登记一个文件。
    @NameInMap("material_form")
    @Validation(required = true)
    public String materialForm;

    // 素材文件类型，须与上传文件的扩展名匹配。可选 IMAGE（图片）、VIDEO（视频）、FONT（字体）、ANIMATION（动画）、AUDIO（音频）。
    @NameInMap("material_type")
    @Validation(required = true)
    public String materialType;

    // 素材登记的目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需具备对应空间的素材管理权限。
    @NameInMap("space_type")
    @Validation(required = true)
    public String spaceType;

    // 后续要做 AI 解析就要传,单文件音视频时长
    @NameInMap("duration_seconds")
    public String durationSeconds;

    // 素材名， 不传用文件名
    @NameInMap("name")
    public String name;

    // 素材使用场景，可省略。填写时选一个编码。
    // 图片与营销场景可选 PRODUCT_IMAGE（商品主图）、PRODUCT_DETAIL_IMAGE（商品详情图）、PRODUCT_ORIGINAL_IMAGE（商品原图）、BANNER（横幅／店招）、SHORT_VIDEO_COVER（自媒体封面）、POSTER（海报／营销活动图）、DIGITAL_HUMAN_IMAGE（数字人形象）、STORE_LOGO（店招／标志）、VIDEO_STICKER（直播贴片）、IMG_OPT（图片优化）。
    // 基金长图与卡片可选 FUND_LONG_IMAGE（基金长图）、SHELF_CARD（货架卡）、FULL_SCREEN_CARD（霸屏卡）、DIRECT_CARD（直达卡）。
    // 视频业务场景可选 GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
    // 其他取值有 FONT（字体）、AUDIO（音频）、VIDEO（视频）、IP_IMAGE（IP 形象）、BRAND_VI（品牌视觉识别）、QR_CODE（二维码）、OTHER（其他）。
    @NameInMap("scene")
    public String scene;

    public static PushAntcloudMarketingagentCreativeMaterialRequest build(java.util.Map<String, ?> map) throws Exception {
        PushAntcloudMarketingagentCreativeMaterialRequest self = new PushAntcloudMarketingagentCreativeMaterialRequest();
        return TeaModel.build(map, self);
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setFileObject(java.io.InputStream fileObject) {
        this.fileObject = fileObject;
        return this;
    }
    public java.io.InputStream getFileObject() {
        return this.fileObject;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setFileObjectName(String fileObjectName) {
        this.fileObjectName = fileObjectName;
        return this;
    }
    public String getFileObjectName() {
        return this.fileObjectName;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setFileId(String fileId) {
        this.fileId = fileId;
        return this;
    }
    public String getFileId() {
        return this.fileId;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setProductCode(String productCode) {
        this.productCode = productCode;
        return this;
    }
    public String getProductCode() {
        return this.productCode;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setMaterialUsage(String materialUsage) {
        this.materialUsage = materialUsage;
        return this;
    }
    public String getMaterialUsage() {
        return this.materialUsage;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setMaterialForm(String materialForm) {
        this.materialForm = materialForm;
        return this;
    }
    public String getMaterialForm() {
        return this.materialForm;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setMaterialType(String materialType) {
        this.materialType = materialType;
        return this;
    }
    public String getMaterialType() {
        return this.materialType;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setSpaceType(String spaceType) {
        this.spaceType = spaceType;
        return this;
    }
    public String getSpaceType() {
        return this.spaceType;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setDurationSeconds(String durationSeconds) {
        this.durationSeconds = durationSeconds;
        return this;
    }
    public String getDurationSeconds() {
        return this.durationSeconds;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public PushAntcloudMarketingagentCreativeMaterialRequest setScene(String scene) {
        this.scene = scene;
        return this;
    }
    public String getScene() {
        return this.scene;
    }

}
