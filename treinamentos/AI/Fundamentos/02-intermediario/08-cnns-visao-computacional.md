# Modulo 08 - CNNs: Visao Computacional

> "Convolutional Neural Networks: o avanco que abriu a era do deep learning."

---

## 8.1 Por que CNNs?

Um MLP para imagens de 224x224 RGB teria 224 * 224 * 3 = 150,528 inputs. Com 1000 neuronios na primeira camada = **150 milhoes de parametros** so na primeira camada. Inviavel e ineficiente.

CNNs resolvem isso com tres ideias:
1. **Conectividade local**: cada neuronio ve apenas uma regiao pequena (receptive field)
2. **Compartilhamento de pesos**: o mesmo filtro e aplicado em toda a imagem
3. **Invariancia a translacao**: um gato no canto e reconhecido como gato no centro

---

## 8.2 Operacao de Convolucao

Um filtro (kernel) desliza sobre a imagem, calculando dot product em cada posicao.

```
Imagem (5x5)         Filtro (3x3)        Feature Map (3x3)
1  0  1  0  1        1  0  1             ?  ?  ?
0  1  0  1  0   *    0  1  0    =        ?  ?  ?
1  0  1  0  1        1  0  1             ?  ?  ?
0  1  0  1  0
1  0  1  0  1

Posicao (0,0): 1*1+0*0+1*1+0*0+1*1+0*0+1*1+0*0+1*1 = 5
```

### Parametros da Convolucao
| Parametro | O que faz | Tipico |
|-----------|-----------|--------|
| **Kernel size** | Tamanho do filtro | 3x3, 5x5, 7x7 |
| **Stride** | Passo do filtro | 1 (padrao), 2 (downsampling) |
| **Padding** | Zeros ao redor da imagem | "same" (manter tamanho), "valid" (sem) |
| **Num. filtros** | Quantos filtros nesta camada | 32, 64, 128, 256 |

### O que os Filtros Aprendem
```
Camada 1: bordas, cores, gradientes          (features simples)
Camada 2: texturas, cantos, padroes          (features intermediarias)
Camada 3: partes de objetos (olhos, rodas)   (features complexas)
Camada N: objetos inteiros, conceitos        (features abstratas)
```

> Referencia visual: https://distill.pub/2017/feature-visualization/

---

## 8.3 Pooling (Sub-amostragem)

Reduz a dimensao espacial mantendo informacoes importantes.

### Max Pooling
```
[1  3 | 2  4]       [3  4]
[5  6 | 7  8]  -->  [6  8]    (pega o maximo de cada regiao 2x2)
```

### Average Pooling
```
[1  3 | 2  4]       [3.75  5.25]
[5  6 | 7  8]  -->                (media de cada regiao)
```

### Global Average Pooling (GAP)
- Faz media de todo o feature map -> 1 valor por filtro
- Substitui camadas fully connected ao final da rede
- Menos parametros, menos overfitting

---

## 8.4 Arquitetura Tipica de CNN

```
Input Image (224x224x3)
    |
Conv2D(32, 3x3) + BatchNorm + ReLU
    |
Conv2D(32, 3x3) + BatchNorm + ReLU
    |
MaxPool(2x2)
    |
Conv2D(64, 3x3) + BatchNorm + ReLU
    |
Conv2D(64, 3x3) + BatchNorm + ReLU
    |
MaxPool(2x2)
    |
Conv2D(128, 3x3) + BatchNorm + ReLU
    |
GlobalAveragePooling
    |
Dense(256) + ReLU + Dropout
    |
Dense(num_classes) + Softmax
```

Padrao moderno: **Conv -> BatchNorm -> Activation -> Pooling** (repetir, aumentando filtros)

---

## 8.5 Arquiteturas Historicas Importantes

### LeNet-5 (1998) - Yann LeCun
- Primeira CNN bem-sucedida (reconhecimento de digitos)
- 2 camadas conv + 3 camadas FC
- Paper: http://yann.lecun.com/exdb/publis/pdf/lecun-98.pdf

### AlexNet (2012) - Krizhevsky, Sutskever, Hinton
- **Marco do deep learning**: venceu ImageNet por margem massiva
- Introduziu ReLU, Dropout, GPU training
- 60M parametros, 8 camadas
- Paper: https://papers.nips.cc/paper/2012/hash/c399862d3b9d6b76c8436e924a68c45b-Abstract.html

### VGGNet (2014) - Simonyan & Zisserman
- Mostrou que profundidade importa (16-19 camadas)
- Usou apenas filtros 3x3 (dois 3x3 = um 5x5, mas menos parametros)
- 138M parametros
- Paper: https://arxiv.org/abs/1409.1556

### GoogLeNet / Inception (2014) - Google
- Introduziu "Inception modules": filtros de multiplos tamanhos em paralelo
- Muito mais eficiente que VGG (5M parametros)
- Paper: https://arxiv.org/abs/1409.4842

### ResNet (2015) - Kaiming He et al.
- **Revolucao**: skip connections (residual connections)
- Permitiu treinar redes de 100+ camadas (ate 1000+)
- Resolveu vanishing gradient em redes profundas
- Paper: https://arxiv.org/abs/1512.03385

```
Skip Connection (Residual Block):
    x ---------> (+) -> ReLU -> output
    |             ^
    --> Conv ->  |
    --> ReLU ->  |
    --> Conv ----

output = F(x) + x    (se F nao aprende nada, output = x: identidade)
```

### EfficientNet (2019) - Google
- Escala sistematicamente: profundidade, largura, resolucao
- SOTA em ImageNet com menos parametros
- Paper: https://arxiv.org/abs/1905.11946

### Vision Transformer (ViT) (2020) - Google
- Aplicou Transformers a imagens (sem convolucao!)
- Divide imagem em patches 16x16 -> sequencia de tokens
- Supera CNNs com dados suficientes
- Paper: https://arxiv.org/abs/2010.11929

---

## 8.6 Transfer Learning

Reusar uma rede pre-treinada (ex: ResNet treinada no ImageNet) para uma nova tarefa.

### Por que funciona
- Features iniciais (bordas, texturas) sao universais
- Economiza dados e tempo de treino massivamente
- Um modelo treinado em 14M imagens carrega conhecimento visual geral

### Abordagens
```
1. Feature Extraction:
   - Congelar todas as camadas convolucionais
   - Substituir e treinar apenas a camada final

2. Fine-tuning:
   - Congelar camadas iniciais
   - Descongelar e treinar camadas finais + nova camada de saida

3. Full fine-tuning:
   - Treinar toda a rede com learning rate baixo
```

```python
import torchvision.models as models

# Carregar ResNet pre-treinada
model = models.resnet50(pretrained=True)

# Congelar todas as camadas
for param in model.parameters():
    param.requires_grad = False

# Substituir ultima camada para nova tarefa (ex: 10 classes)
model.fc = nn.Linear(2048, 10)
```

> Referencia: PyTorch - Transfer Learning Tutorial:
> https://pytorch.org/tutorials/beginner/transfer_learning_tutorial.html

---

## 8.7 Tarefas de Visao Computacional

| Tarefa | Descricao | Exemplo de Modelo |
|--------|-----------|-------------------|
| **Classificacao** | "O que e esta imagem?" | ResNet, ViT |
| **Deteccao de objetos** | "Onde estao os objetos?" (bounding boxes) | YOLO, Faster R-CNN |
| **Segmentacao semantica** | Classificar cada pixel | U-Net, DeepLab |
| **Segmentacao de instancia** | Separar objetos individuais | Mask R-CNN |
| **Geracao de imagens** | Criar novas imagens | GANs, Diffusion |
| **Super-resolucao** | Aumentar resolucao | ESRGAN |
| **Estimacao de pose** | Detectar posicao do corpo | OpenPose |

> Referencia: Papers With Code - Computer Vision:
> https://paperswithcode.com/area/computer-vision

---

## 8.8 Data Augmentation para Imagens

```python
from torchvision import transforms

transform = transforms.Compose([
    transforms.RandomHorizontalFlip(p=0.5),
    transforms.RandomRotation(15),
    transforms.RandomCrop(224, padding=4),
    transforms.ColorJitter(brightness=0.2, contrast=0.2),
    transforms.RandomAffine(degrees=0, translate=(0.1, 0.1)),
    transforms.ToTensor(),
    transforms.Normalize(mean=[0.485, 0.456, 0.406],
                         std=[0.229, 0.224, 0.225])
])
```

---

## Referencias Oficiais do Modulo

1. Stanford CS231n - CNNs for Visual Recognition: https://cs231n.stanford.edu/
2. Deep Learning Book - Cap. 9 (CNNs): https://www.deeplearningbook.org/contents/convnets.html
3. Distill - Feature Visualization: https://distill.pub/2017/feature-visualization/
4. PyTorch Vision: https://pytorch.org/vision/stable/
5. ResNet Paper: https://arxiv.org/abs/1512.03385
6. ViT Paper: https://arxiv.org/abs/2010.11929
7. Papers With Code - Image Classification: https://paperswithcode.com/task/image-classification

---

## Exercicios Teoricos

**ET-01**: Explique por que CNNs sao mais eficientes que MLPs para processar imagens. Quais as tres propriedades-chave?

**ET-02**: O que sao skip connections (ResNet) e por que permitiram treinar redes muito mais profundas?

**ET-03**: Calcule o numero de parametros de uma camada Conv2D com: input 32x32x3, 16 filtros de 3x3, stride=1, padding=same.

**ET-04**: Explique Transfer Learning. Por que um modelo treinado no ImageNet e util para classificar raio-X medico, mesmo sendo dominios completamente diferentes?

**ET-05**: Qual a diferenca entre classificacao, deteccao e segmentacao em visao computacional?

**ET-06**: Vision Transformers (ViT) nao usam convolucao. Como eles processam imagens? Qual a vantagem sobre CNNs?

---

## Exercicios Praticos

**EP-01 - CNN do Zero para CIFAR-10**:
```python
import torch
import torch.nn as nn
import torchvision

# 1. Carregue CIFAR-10 com data augmentation
# 2. Implemente CNN: 3 blocos conv (32->64->128) + FC
# 3. Treine por 30 epochs com Adam
# 4. Plote train/val accuracy e loss
# 5. Qual acuracia final no test set?
# 6. Visualize filtros da primeira camada - o que aprenderam?
```

**EP-02 - Transfer Learning**:
```python
# 1. Baixe um dataset pequeno (ex: Flowers-102 ou Food-101)
# 2. Use ResNet50 pre-treinada do PyTorch
# 3. Abordagem 1: Feature Extraction (congelar tudo)
# 4. Abordagem 2: Fine-tuning (descongelar ultimas camadas)
# 5. Compare acuracia e tempo de treino de ambas
# 6. Com quantas imagens por classe o transfer learning supera treino do zero?
```

**EP-03 - Visualizacao de Features**:
```python
# 1. Carregue uma ResNet pre-treinada
# 2. Passe uma imagem pelo modelo
# 3. Extraia os feature maps de cada bloco residual
# 4. Visualize os feature maps como grids de imagens
# 5. O que cada camada "ve"? (bordas -> texturas -> partes -> objetos)
```

**EP-04 - Comparacao de Arquiteturas**:
```python
# 1. No CIFAR-10, compare:
#    - CNN simples (sua implementacao)
#    - VGG-like (filtros 3x3, profunda)
#    - ResNet-like (com skip connections)
# 2. Use o MESMO numero total de parametros (~1M)
# 3. Compare: acuracia final, velocidade de convergencia
# 4. Skip connections ajudam mesmo com poucos layers?
```

**EP-05 - Deteccao de Objetos (Bonus)**:
```python
# 1. Use um modelo YOLO pre-treinado (ultralytics)
# 2. Rode deteccao em 5 imagens suas
# 3. Visualize as bounding boxes e classes detectadas
# 4. Qual o FPS (frames por segundo) no seu hardware?
# 5. Compare YOLOv8-nano vs YOLOv8-large: speed vs accuracy
```
