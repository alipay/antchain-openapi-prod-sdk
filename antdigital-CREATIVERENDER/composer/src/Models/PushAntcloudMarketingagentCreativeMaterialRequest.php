<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;
use GuzzleHttp\Psr7\Stream;

class PushAntcloudMarketingagentCreativeMaterialRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'fileId' => 'file_id',
        'productCode' => 'product_code',
        'materialUsage' => 'material_usage',
        'materialForm' => 'material_form',
        'materialType' => 'material_type',
        'spaceType' => 'space_type',
        'durationSeconds' => 'duration_seconds',
        'name' => 'name',
        'scene' => 'scene',
    ];
    public function validate() {
        Model::validateRequired('fileId', $this->fileId, true);
        Model::validateRequired('productCode', $this->productCode, true);
        Model::validateRequired('materialUsage', $this->materialUsage, true);
        Model::validateRequired('materialForm', $this->materialForm, true);
        Model::validateRequired('materialType', $this->materialType, true);
        Model::validateRequired('spaceType', $this->spaceType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->fileObject) {
            $res['fileObject'] = $this->fileObject;
        }
        if (null !== $this->fileObjectName) {
            $res['fileObjectName'] = $this->fileObjectName;
        }
        if (null !== $this->fileId) {
            $res['file_id'] = $this->fileId;
        }
        if (null !== $this->productCode) {
            $res['product_code'] = $this->productCode;
        }
        if (null !== $this->materialUsage) {
            $res['material_usage'] = $this->materialUsage;
        }
        if (null !== $this->materialForm) {
            $res['material_form'] = $this->materialForm;
        }
        if (null !== $this->materialType) {
            $res['material_type'] = $this->materialType;
        }
        if (null !== $this->spaceType) {
            $res['space_type'] = $this->spaceType;
        }
        if (null !== $this->durationSeconds) {
            $res['duration_seconds'] = $this->durationSeconds;
        }
        if (null !== $this->name) {
            $res['name'] = $this->name;
        }
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return PushAntcloudMarketingagentCreativeMaterialRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['fileObject'])){
            $model->fileObject = $map['fileObject'];
        }
        if(isset($map['fileObjectName'])){
            $model->fileObjectName = $map['fileObjectName'];
        }
        if(isset($map['file_id'])){
            $model->fileId = $map['file_id'];
        }
        if(isset($map['product_code'])){
            $model->productCode = $map['product_code'];
        }
        if(isset($map['material_usage'])){
            $model->materialUsage = $map['material_usage'];
        }
        if(isset($map['material_form'])){
            $model->materialForm = $map['material_form'];
        }
        if(isset($map['material_type'])){
            $model->materialType = $map['material_type'];
        }
        if(isset($map['space_type'])){
            $model->spaceType = $map['space_type'];
        }
        if(isset($map['duration_seconds'])){
            $model->durationSeconds = $map['duration_seconds'];
        }
        if(isset($map['name'])){
            $model->name = $map['name'];
        }
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // string
    /**
     * @description 待上传文件
     * @var Stream
     */
    public $fileObject;

    /**
     * @description 待上传文件名
     * @var string
     */
    public $fileObjectName;

    /**
     * @var string
     */
    public $fileId;

    // 产品类型
    /**
     * @var string
     */
    public $productCode;

    // 素材用途，必填，二选一。INPUT_ELEMENT（输入元素）用于登记创作时直接使用的素材，例如商品原图。REFERENCE_STYLE（参考样式）用于登记供创作时参考风格或构图的素材，例如参考海报。
    /**
     * @var string
     */
    public $materialUsage;

    // 固定传 SINGLE，每次登记一个文件。
    /**
     * @var string
     */
    public $materialForm;

    // 素材文件类型，须与上传文件的扩展名匹配。可选 IMAGE（图片）、VIDEO（视频）、FONT（字体）、ANIMATION（动画）、AUDIO（音频）。
    /**
     * @var string
     */
    public $materialType;

    // 素材登记的目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需具备对应空间的素材管理权限。
    /**
     * @var string
     */
    public $spaceType;

    // 后续要做 AI 解析就要传,单文件音视频时长
    /**
     * @var string
     */
    public $durationSeconds;

    // 素材名， 不传用文件名
    /**
     * @var string
     */
    public $name;

    // 素材使用场景，可省略。填写时选一个编码。
    // 图片与营销场景可选 PRODUCT_IMAGE（商品主图）、PRODUCT_DETAIL_IMAGE（商品详情图）、PRODUCT_ORIGINAL_IMAGE（商品原图）、BANNER（横幅／店招）、SHORT_VIDEO_COVER（自媒体封面）、POSTER（海报／营销活动图）、DIGITAL_HUMAN_IMAGE（数字人形象）、STORE_LOGO（店招／标志）、VIDEO_STICKER（直播贴片）、IMG_OPT（图片优化）。
    // 基金长图与卡片可选 FUND_LONG_IMAGE（基金长图）、SHELF_CARD（货架卡）、FULL_SCREEN_CARD（霸屏卡）、DIRECT_CARD（直达卡）。
    // 视频业务场景可选 GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
    // 其他取值有 FONT（字体）、AUDIO（音频）、VIDEO（视频）、IP_IMAGE（IP 形象）、BRAND_VI（品牌视觉识别）、QR_CODE（二维码）、OTHER（其他）。
    /**
     * @var string
     */
    public $scene;

}
