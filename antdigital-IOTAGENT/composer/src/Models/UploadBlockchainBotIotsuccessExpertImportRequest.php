<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UploadBlockchainBotIotsuccessExpertImportRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'instanceId' => 'instance_id',
        'fileName' => 'file_name',
        'contentLength' => 'content_length',
        'sha256' => 'sha256',
    ];
    public function validate() {
        Model::validateRequired('instanceId', $this->instanceId, true);
        Model::validateRequired('fileName', $this->fileName, true);
        Model::validateRequired('contentLength', $this->contentLength, true);
        Model::validateRequired('sha256', $this->sha256, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->instanceId) {
            $res['instance_id'] = $this->instanceId;
        }
        if (null !== $this->fileName) {
            $res['file_name'] = $this->fileName;
        }
        if (null !== $this->contentLength) {
            $res['content_length'] = $this->contentLength;
        }
        if (null !== $this->sha256) {
            $res['sha256'] = $this->sha256;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UploadBlockchainBotIotsuccessExpertImportRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['instance_id'])){
            $model->instanceId = $map['instance_id'];
        }
        if(isset($map['file_name'])){
            $model->fileName = $map['file_name'];
        }
        if(isset($map['content_length'])){
            $model->contentLength = $map['content_length'];
        }
        if(isset($map['sha256'])){
            $model->sha256 = $map['sha256'];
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

    // 云实例ID，认证租户内归属校验
    /**
     * @var string
     */
    public $instanceId;

    // 专家包ZIP文件名
    /**
     * @var string
     */
    public $fileName;

    // 文件字节数
    /**
     * @var int
     */
    public $contentLength;

    // 文件SHA-256摘要，十六进制小写
    /**
     * @var string
     */
    public $sha256;

}
