<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;
use GuzzleHttp\Psr7\Stream;

class CommitSilentauthFileRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'fileId' => 'file_id',
        'caAgreementFileId' => 'ca_agreement_file_id',
    ];
    public function validate() {
        Model::validateRequired('authId', $this->authId, true);
        Model::validateRequired('fileId', $this->fileId, true);
        Model::validateRequired('caAgreementFileId', $this->caAgreementFileId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->authId) {
            $res['auth_id'] = $this->authId;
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
        if (null !== $this->caAgreementFileId) {
            $res['ca_agreement_file_id'] = $this->caAgreementFileId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CommitSilentauthFileRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['auth_id'])){
            $model->authId = $map['auth_id'];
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
        if(isset($map['ca_agreement_file_id'])){
            $model->caAgreementFileId = $map['ca_agreement_file_id'];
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

    // 授权流程ID（OFFLINE 发起的返回值）
    /**
     * @var string
     */
    public $authId;

    // 授权书文件ID（盖章后上传取得）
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

    // 电子认证服务协议文件ID
    /**
     * @var string
     */
    public $caAgreementFileId;

}
