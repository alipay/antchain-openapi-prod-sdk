<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class UploadFileRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'fileName' => 'file_name',
        'fileSize' => 'file_size',
        'contentMd5' => 'content_md5',
        'contentType' => 'content_type',
        'convert2Pdf' => 'convert2_pdf',
        'srcTenantId' => 'src_tenant_id',
        'srcMerchantId' => 'src_merchant_id',
    ];
    public function validate() {
        Model::validateRequired('fileName', $this->fileName, true);
        Model::validateRequired('fileSize', $this->fileSize, true);
        Model::validateRequired('contentMd5', $this->contentMd5, true);
        Model::validateRequired('contentType', $this->contentType, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->fileName) {
            $res['file_name'] = $this->fileName;
        }
        if (null !== $this->fileSize) {
            $res['file_size'] = $this->fileSize;
        }
        if (null !== $this->contentMd5) {
            $res['content_md5'] = $this->contentMd5;
        }
        if (null !== $this->contentType) {
            $res['content_type'] = $this->contentType;
        }
        if (null !== $this->convert2Pdf) {
            $res['convert2_pdf'] = $this->convert2Pdf;
        }
        if (null !== $this->srcTenantId) {
            $res['src_tenant_id'] = $this->srcTenantId;
        }
        if (null !== $this->srcMerchantId) {
            $res['src_merchant_id'] = $this->srcMerchantId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UploadFileRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['file_name'])){
            $model->fileName = $map['file_name'];
        }
        if(isset($map['file_size'])){
            $model->fileSize = $map['file_size'];
        }
        if(isset($map['content_md5'])){
            $model->contentMd5 = $map['content_md5'];
        }
        if(isset($map['content_type'])){
            $model->contentType = $map['content_type'];
        }
        if(isset($map['convert2_pdf'])){
            $model->convert2Pdf = $map['convert2_pdf'];
        }
        if(isset($map['src_tenant_id'])){
            $model->srcTenantId = $map['src_tenant_id'];
        }
        if(isset($map['src_merchant_id'])){
            $model->srcMerchantId = $map['src_merchant_id'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 文件名称，必须带真实扩展名
    /**
     * @var string
     */
    public $fileName;

    // 文件大小，单位 byte，不超过 20MB
    /**
     * @var int
     */
    public $fileSize;

    // 文件 MD5 的 base64 编码
    /**
     * @var string
     */
    public $contentMd5;

    // 文件 MIME 类型
    /**
     * @var string
     */
    public $contentType;

    // 是否转 PDF，默认 false
    /**
     * @var bool
     */
    public $convert2Pdf;

    // 来源租户ID
    /**
     * @var string
     */
    public $srcTenantId;

    // 来源商户统一社会信用代码
    /**
     * @var string
     */
    public $srcMerchantId;

}
