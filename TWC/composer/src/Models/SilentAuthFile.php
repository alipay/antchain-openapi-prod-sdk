<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class SilentAuthFile extends Model {
    protected $_name = [
        'accountId' => 'account_id',
        'contentMd5' => 'content_md5',
        'contentType' => 'content_type',
        'convert2Pdf' => 'convert_2_pdf',
        'fileSize' => 'file_size',
        'fileName' => 'file_name',
    ];
    public function validate() {
        Model::validateRequired('accountId', $this->accountId, true);
        Model::validateRequired('contentMd5', $this->contentMd5, true);
        Model::validateRequired('contentType', $this->contentType, true);
        Model::validateRequired('convert2Pdf', $this->convert2Pdf, true);
        Model::validateRequired('fileSize', $this->fileSize, true);
        Model::validateRequired('fileName', $this->fileName, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->accountId) {
            $res['account_id'] = $this->accountId;
        }
        if (null !== $this->contentMd5) {
            $res['content_md5'] = $this->contentMd5;
        }
        if (null !== $this->contentType) {
            $res['content_type'] = $this->contentType;
        }
        if (null !== $this->convert2Pdf) {
            $res['convert_2_pdf'] = $this->convert2Pdf;
        }
        if (null !== $this->fileSize) {
            $res['file_size'] = $this->fileSize;
        }
        if (null !== $this->fileName) {
            $res['file_name'] = $this->fileName;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SilentAuthFile
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['account_id'])){
            $model->accountId = $map['account_id'];
        }
        if(isset($map['content_md5'])){
            $model->contentMd5 = $map['content_md5'];
        }
        if(isset($map['content_type'])){
            $model->contentType = $map['content_type'];
        }
        if(isset($map['convert_2_pdf'])){
            $model->convert2Pdf = $map['convert_2_pdf'];
        }
        if(isset($map['file_size'])){
            $model->fileSize = $map['file_size'];
        }
        if(isset($map['file_name'])){
            $model->fileName = $map['file_name'];
        }
        return $model;
    }
    // 所属账号id，即个人账号id或机构账号id。如不传，则默认属于对接平台
    /**
     * @example 1780544516612
     * @var string
     */
    public $accountId;

    // 先计算文件md5值，在对该md5值进行base64编码
    /**
     * @example eGMHwA4TWnbg6PYKMxreUQ==
     * @var string
     */
    public $contentMd5;

    // 目标文件的MIME类型
    /**
     * @example application/octet-stream
     * @var string
     */
    public $contentType;

    // 是否需要转成pdf，如果模板文件为.doc/.docx 传true，为pdf传false
    /**
     * @example false
     * @var bool
     */
    public $convert2Pdf;

    // 文件大小，单位byte
    /**
     * @example 2542635
     * @var int
     */
    public $fileSize;

    // 文件名称（必须带上文件扩展名，不然会导致后续发起流程校验过不去 示例：合同.pdf ）
    /**
     * @example 附件.pdf
     * @var string
     */
    public $fileName;

}
