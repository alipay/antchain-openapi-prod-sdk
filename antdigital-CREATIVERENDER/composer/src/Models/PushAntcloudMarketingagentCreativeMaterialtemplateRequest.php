<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;
use GuzzleHttp\Psr7\Stream;

class PushAntcloudMarketingagentCreativeMaterialtemplateRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'fileId' => 'file_id',
        'productCode' => 'product_code',
        'materialType' => 'material_type',
        'spaceType' => 'space_type',
        'durationSeconds' => 'duration_seconds',
        'requestId' => 'request_id',
        'name' => 'name',
        'scene' => 'scene',
    ];
    public function validate() {
        Model::validateRequired('fileId', $this->fileId, true);
        Model::validateRequired('productCode', $this->productCode, true);
        Model::validateRequired('materialType', $this->materialType, true);
        Model::validateRequired('spaceType', $this->spaceType, true);
        Model::validateRequired('durationSeconds', $this->durationSeconds, true);
        Model::validateRequired('requestId', $this->requestId, true);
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
        if (null !== $this->materialType) {
            $res['material_type'] = $this->materialType;
        }
        if (null !== $this->spaceType) {
            $res['space_type'] = $this->spaceType;
        }
        if (null !== $this->durationSeconds) {
            $res['duration_seconds'] = $this->durationSeconds;
        }
        if (null !== $this->requestId) {
            $res['request_id'] = $this->requestId;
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
     * @return PushAntcloudMarketingagentCreativeMaterialtemplateRequest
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
        if(isset($map['material_type'])){
            $model->materialType = $map['material_type'];
        }
        if(isset($map['space_type'])){
            $model->spaceType = $map['space_type'];
        }
        if(isset($map['duration_seconds'])){
            $model->durationSeconds = $map['duration_seconds'];
        }
        if(isset($map['request_id'])){
            $model->requestId = $map['request_id'];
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

    // Creative 产品编码。可选 RETAIL（零售）或 FUND（基金）。
    /**
     * @var string
     */
    public $productCode;

    // 固定传 VIDEO。支持 MP4、MOV、WEBM，文件扩展名须与类型一致，单文件最大 100 MiB。
    /**
     * @var string
     */
    public $materialType;

    // 目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需要对应空间的素材管理权限。
    /**
     * @var string
     */
    public $spaceType;

    // 视频实际时长，必填。以秒为单位传十进制字符串，取值大于 0 且不超过 30，支持小数。
    /**
     * @var string
     */
    public $durationSeconds;

    // 每次上传视频均必填，由调用方生成，最多 64 个字符。同一用户在同一租户重试同一次上传时沿用原值，以复用原任务。新文件或新请求使用新值。
    /**
     * @var string
     */
    public $requestId;

    // 模板展示名称。省略时使用上传文件的原文件名。
    /**
     * @var string
     */
    public $name;

    // 选填一个视频场景。GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
    /**
     * @var string
     */
    public $scene;

}
